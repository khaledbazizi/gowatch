# gowatch

monitoring tool for linux servers, with a web dashboard to see the stats of all your servers and services in one page

## Idea

- An **agent** runs on each server and sends stats to a **server** that shows them on a web page. Single static binary written in Go.
- It tracks system stats, services, backups, databases and more.
