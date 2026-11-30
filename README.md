# gowatch

monitoring tool for linux servers, with a web dashboard to see the stats of all your servers and services in one page

### features

- An **agent** runs on each server and sends stats to a **server** that shows them on a web page. Single static binary written in Go.
- It tracks system stats, services, backups, databases and more.


### build

```
make build

# monitoring machine
export GOWATCH_TOKEN=$(head -c 16 /dev/urandom | od -An -tx1 | tr -d ' \n')
./bin/gowatch server                  # dashboard on http://localhost:8080

# each server
GOWATCH_TOKEN=<token> ./gowatch agent --server http://SERVER_IP:8080
```


### TODO

- [ ] service checks (nginx, wireGuard, postgresql)
- [ ] backup checks
- [ ] alerts
