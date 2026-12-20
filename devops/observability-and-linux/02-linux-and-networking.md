# Linux — 02: Debugging & Networking Essentials

## Essential Troubleshooting Commands
```bash
# CPU & processes
top / htop                       # live CPU, RAM, load average
ps aux | grep python             # find processes
uptime                           # 1 / 5 / 15 min load average

# Memory & disk
free -h                          # RAM / swap / cache
df -h                            # disk space per filesystem
du -sh *                         # directory sizes
iostat -xz 1                     # disk I/O wait & utilization

# Networking & ports
ss -tulpn                        # listening TCP/UDP ports + PIDs
lsof -i :8000                    # process using port 8000
dig example.com +short           # DNS resolution
curl -vI https://example.com     # headers, TLS handshake, status
nc -zv host 5432                 # TCP port connectivity
traceroute host                  # network hops

# Services & logs
systemctl status myapp
journalctl -u myapp -f --since "10 minutes ago"
```

## Quick Incident Checklist
1. Is the service running (`systemctl` / `kubectl get pods`)?
2. Is it out of CPU, RAM (`OOMKilled`), or disk?
3. Is DNS / TCP / TLS reachable to DB, Redis, and upstream APIs?
4. What changed right before the incident (recent deploy, config, migration)?
