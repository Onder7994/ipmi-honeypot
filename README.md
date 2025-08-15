# go-ipmi

Wrapper over ipmi-sim. It (ipmi-sim) has everything, but implementing ipmi protocols will be difficult. The honeypot data is used as a proxy to ipmi-sim with logging, etc.
 
### Testing and running

Build and run:
```bash
docker-compose -f docker/docker-compose.yml up -d
```

Check with ipmitool:
Password here `./docker/ipmi_sim_configs/lan.conf`
```bash
ipmitool -I lanplus -H 127.0.0.1 -U <username> -P <password> chassis status
```

Check with nmap:
```bash
nmap -sU --script ipmi-version -p 623 127.0.0.1
```

Check CVE-2013-4786 with metasploit:
```bash
msfconsole -q -x "
use auxiliary/scanner/ipmi/ipmi_dumphashes;
set RHOSTS 127.0.0.1;
set RPORT 623;
run; exit"
```

Get hash like <user>:<hash> and password. If you can't find password, better wil use john, hashcat for crack.

Get password hash for john:
```bash
msfconsole -q -x "
use auxiliary/scanner/ipmi/ipmi_dumphashes;
set RHOSTS 127.0.0.1;
set RPORT 623;
set OUTPUT_JOHN_FILE /tmp/ipmi.john;
run; exit"
```

Crack with john:
```bash
sudo john --format=rakp --wordlist=<path/to/worldlist> /tmp/ipmi.john
```

### Environment
1. **LISTEN_ADDR** - app address.
2. **BACKEND_ADDR** - app backend(ipmi-sim).
3. **IDLE_TTL** - This is the “inactivity” timeout for peer-to-peer UDP mappings.
When a client sends the first packet, the proxy creates a dedicated connection to the backend (ipmi_sim) for it — a separate UDPConn. If there is no traffic from this client for longer than IdleTTL, the mapping is closed and cleared (to avoid multiplying open sockets/memory).