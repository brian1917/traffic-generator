# Traffic Generator

## Description
A utility for generating traffic in a lab. The utility opens listening ports and generates traffic.

## Documentation
Run `traffic-generator -h` for documentation.


## Timing between sends
The `continuous` command waits a random time between each send. By default the wait is between 60 and 600 seconds.
Use `--min` and `--max` (in seconds) to change it, for example to see traffic sooner in a demo:

```
traffic-generator continuous traffic.csv --min 5 --max 30
```

Limits: `--min` must be between 5 and 300 seconds (5 minutes), `--max` can be no more than 3600 seconds (60 minutes), and `--max` must be at least 6x `--min`. If you only pass `--min`, the max is raised to 6x `--min` when the default of 600 would be too small.
