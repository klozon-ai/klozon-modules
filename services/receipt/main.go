// A loopback-only reference connector. A receipt proves ingestion, not delivery.
package main

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/klozon-ai/klozon/service"
)

//go:embed migrations receipt.json
var files embed.FS

func record(ctx context.Context, db service.DB, site, key string, body []byte) (string, error) {
	id := fmt.Sprintf("%x", sha256.Sum256([]byte(site+"\x00"+key)))
	hash := fmt.Sprintf("%x", sha256.Sum256(body))
	tx, err := db.BeginTx(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	var existing string
	err = tx.QueryRowContext(ctx, "SELECT payload_digest FROM svc_receipt_log WHERE request_id=?", id).Scan(&existing)
	if err == nil {
		if existing != hash {
			return "", conflict
		}
		return id, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return "", err
	}
	if _, err = tx.ExecContext(ctx, "INSERT INTO svc_receipt_log(request_id,payload_digest,recorded) VALUES(?,?,?)", id, hash, time.Now().Unix()); err != nil {
		return "", err
	}
	if err = service.EmitTx(ctx, tx, "receipt.recorded", site, "receipt", id, "{}"); err != nil {
		return "", err
	}
	return id, tx.Commit()
}

var conflict = errors.New("idempotency conflict")

func handler(db service.DB, site, secret string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /receive", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if len(secret) < 32 || subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+secret)) != 1 {
			w.WriteHeader(401)
			return
		}
		key := r.Header.Get("Idempotency-Key")
		raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
		if err != nil || !json.Valid(raw) || len(key) == 0 || len(key) > 256 {
			w.WriteHeader(400)
			return
		}
		id, err := record(r.Context(), db, site, key, raw)
		if errors.Is(err, conflict) {
			w.WriteHeader(409)
			return
		}
		if err != nil {
			w.WriteHeader(503)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"receipt": id})
	})
	return mux
}
func run() error {
	dir := flag.String("dir", ".", "workspace")
	profile := flag.String("env", "", "database profile")
	port := flag.Int("port", 8182, "loopback port")
	flag.Parse()
	command := flag.Arg(0)
	permission := "receipt:serve"
	if command == "migrate" {
		permission = "db:migrate"
	} else if command != "serve" {
		return errors.New("choose migrate or serve")
	}
	ctx := context.Background()
	db, site, actor, err := service.OpenSite(ctx, *dir, *profile, permission)
	if err != nil {
		return err
	}
	defer db.Close()
	if err = service.Audit(ctx, db, service.AuditEntry{Command: "receipt." + command, AgentName: actor.AgentName, Permission: permission, Site: site, Status: "started"}); err != nil {
		return err
	}
	if command == "migrate" {
		_, err = service.Migrate(ctx, db, files)
		return err
	}
	secret := os.Getenv("RECEIPT_SECRET")
	if len(secret) < 32 {
		return errors.New("RECEIPT_SECRET requires 32 bytes")
	}
	raw, _ := files.ReadFile("receipt.json")
	c, err := service.ParseContract(raw)
	if err != nil {
		return err
	}
	probe := func(ctx context.Context) error {
		rows, err := db.QueryContext(ctx, "SELECT 1 FROM svc_receipt_log WHERE 1=0")
		if err != nil {
			return err
		}
		return rows.Close()
	}
	if err = probe(ctx); err != nil {
		return err
	}
	srv := http.Server{Addr: fmt.Sprintf("127.0.0.1:%d", *port), Handler: c.Handler(site, probe, handler(db, site, secret)), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 20 * time.Second}
	return srv.ListenAndServe()
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
