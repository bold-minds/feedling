# Feedling

Feedling is a feed reader that runs on your computer: one Go program with the web app inside it, opened in your
browser at an address only this computer can reach.

## Run it

```
task install PREFIX=$HOME/.local   # builds the web app, then the program, into $PREFIX/bin
feedling                           # opens http://127.0.0.1:8080; -addr sets another address
```

## Check it

`task fast` is the quick loop; `task validate` runs every standard check, as CI does.
