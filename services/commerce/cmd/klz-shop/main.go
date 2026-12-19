// klz-shop is an optional service. It is never linked into the engine.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	commerce "github.com/klozon-ai/klozon-modules/services/commerce"
	"github.com/klozon-ai/klozon/service"
	"github.com/spf13/cobra"
)

type options struct {
	dir, env, host, provider string
	port                     int
	strict                   bool
	db                       service.DB
	site                     string
	actor                    *service.Principal
}

func main() {
	o := &options{provider: os.Getenv("SHOP_PAYMENT_PROVIDER")}
	if o.provider == "" {
		o.provider = "disabled"
	}
	root := &cobra.Command{Use: "klz-shop", SilenceUsage: true, SilenceErrors: true, Short: "Operate one independently installed storefront"}
	f := root.PersistentFlags()
	f.StringVar(&o.dir, "dir", ".", "site workspace")
	f.StringVar(&o.env, "env", "", "workspace database profile")
	f.BoolVar(&o.strict, "strict", true, "require production credentials and disable mock payments")
	root.AddCommand(&cobra.Command{Use: "migrate", Short: "Install storefront tables after klz db migrate", Args: cobra.NoArgs, Annotations: map[string]string{"permission": "db:migrate"}, RunE: func(c *cobra.Command, _ []string) error {
		applied, err := commerce.Migrate(c.Context(), o.db)
		if err != nil {
			return err
		}
		return success(map[string]any{"site": o.site, "applied": applied})
	}})
	serve := &cobra.Command{Use: "serve", Short: "Start the storefront HTTP service", Args: cobra.NoArgs, Annotations: map[string]string{"permission": "shop:serve"}, RunE: o.serve}
	serve.Flags().StringVar(&o.host, "host", "127.0.0.1", "listen address")
	serve.Flags().IntVar(&o.port, "port", 8181, "listen port")
	root.AddCommand(serve)
	registerOrders(root, o)
	for _, c := range root.Commands() {
		execute := c.RunE
		c.RunE = func(cmd *cobra.Command, args []string) error {
			perm := cmd.Annotations["permission"]
			if perm == "" {
				return fmt.Errorf("operation has no declared permission")
			}
			db, site, p, err := service.OpenSite(cmd.Context(), o.dir, o.env, perm)
			if err != nil {
				return err
			}
			defer db.Close()
			o.db, o.site, o.actor = db, site, p
			entry := service.AuditEntry{Site: site, Command: cmd.CommandPath(), AgentName: p.AgentName, TokenPrefix: p.TokenPrefix, Status: "started", Permission: perm}
			if err = service.Audit(cmd.Context(), db, entry); err != nil {
				return err
			}
			err = execute(cmd, args)
			entry.Status = "succeeded"
			if err != nil {
				entry.Status = "failed"
			}
			if auditErr := service.Audit(context.Background(), db, entry); auditErr != nil {
				return errors.Join(err, errors.New("audit failed; verify outcome before retry"))
			}
			return err
		}
	}
	if err := root.Execute(); err != nil {
		_ = json.NewEncoder(os.Stderr).Encode(map[string]any{"ok": false, "error": err.Error()})
		os.Exit(1)
	}
}
func success(data any) error {
	return json.NewEncoder(os.Stdout).Encode(map[string]any{"ok": true, "data": data})
}
func (o *options) serve(c *cobra.Command, _ []string) error {
	if o.strict && len(os.Getenv("SHOP_SESSION_SECRET")) < 32 {
		return errors.New("SHOP_SESSION_SECRET requires at least 32 bytes")
	}
	if err := commerce.Ready(c.Context(), o.db); err != nil {
		return err
	}
	h := commerce.NewHandler(o.db, nil, nil)
	if err := h.Configure(c.Context(), o.strict, o.provider); err != nil {
		return err
	}
	if target := h.WebhookSite(); target != "" && target != o.site {
		return errors.New("merchant site mismatch")
	}
	if raw := os.Getenv("SHOP_SESSION_TTL"); raw != "" {
		ttl, err := time.ParseDuration(raw)
		if err != nil || ttl <= 0 {
			return fmt.Errorf("invalid session lifetime")
		}
		h.SetSessionTTL(ttl)
	}
	ctx, stop := signal.NotifyContext(c.Context(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	contract, err := commerce.Contract()
	if err != nil {
		return err
	}
	srv := http.Server{Addr: net.JoinHostPort(o.host, strconv.Itoa(o.port)), Handler: contract.Handler(o.site, func(ctx context.Context) error { return commerce.Ready(ctx, o.db) }, h.Routes(o.site)), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 20 * time.Second, WriteTimeout: 45 * time.Second, IdleTimeout: time.Minute}
	done := make(chan error, 1)
	go func() { done <- srv.ListenAndServe() }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		deadline, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		return srv.Shutdown(deadline)
	}
}
