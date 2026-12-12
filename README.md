# Advent of Code
Solutions to Advent of Code, year by year

![Christmas image of a crib with a gopher](./image.png)

## This year - 2026

I will use golang, as it is the language I use the most these days.

## Add a new day or year

Create a <year>/day_<DD> at the repository root from a template using

```shell
go run ./aoc new
```

The template is <year>/template if it exists, otherwise the default embedded one.
Day defaults to today (only during December 1-25), year defaults to the current year.

Usage:
  aoc new [flags]

Flags:
  -d, --day int    day of the puzzle, between 1 and 25 (default today)
  -h, --help       help for new
  -y, --year int   4 digits year of the puzzle (default current year)

Examples:

```shell
go run ./aoc new
go run ./aoc new --day 3
go run ./aoc new -d 3 -y 2024
```

## Past years

* [2020](2020)
* [2021](2021)
* [2022](2022)