# logtail-merge

`logtail` merges several log files into one stream ordered by the timestamp
prefix at the start of each line. Lines without a timestamp inherit the last
one seen in the same file.

```sh
go run . /var/log/a.log /var/log/b.log --follow
```

Output is `time source text`; `--format json` prints one object per line
instead. `--from` takes an RFC3339 cutoff and `--buffer` sets the read buffer
size.

```sh
go test ./...
```

Source: https://github.com/isito-pillo/logtail-merge
