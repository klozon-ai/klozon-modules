// Launch in a dedicated PM2 process with only this identity's environment.
module.exports = { apps: [{
  name: "klz-consumer",
  script: "/opt/host/host.py",
  interpreter: "python3",
  args: ["--site", "/srv/site", "--state", "/var/lib/klz-consumer", "--", "/opt/adapter/run"],
  autorestart: true,
  stop_exit_codes: [2],
  restart_delay: 15000,
  kill_timeout: 20000
}] };
