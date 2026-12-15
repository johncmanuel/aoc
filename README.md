# John's Advent of Code Solutions

Let's get it

## Setup

1. Get session cookie from browser. See [this GitHub issue](https://github.com/wimglenn/advent-of-code-wim/issues/1) for instructions. Then insert it into a .env file
2. Run `uv sync` and `source .venv/bin/activate` to use the project environment. Run `python main.py -h` for commands.

## Commands

```bash
# setup environment 
python main.py make -y <2020, 2021, etc.> -d <1, 2, 3, etc.>

# run solutions 
python main.py run -y <2020, 2021, etc.> -d <1, 2, 3, etc.>

# for setting up and running today's challenge, don't include flags.
```

`make` creates an empty `example.txt` for sample input if the file is missing, even when the solution already exists.

### Go solutions

Install Go 1.21 or newer and run these commands from the repository root.

```bash
python main.py make -y 2025 -d 1 --lang go
# Edit solns/2025/day01/soln.go
python main.py run -y 2025 -d 1 --lang go
```

Go and Python share `input.txt`. Each language has its own solution file, so
you can solve the same day in both. Omit `--lang` to use Python.

The Go runner uses `go run .` inside the day directory. You can add helper
files there or run that command directly. The template passes each part
a slice of input lines and prints zero until you implement it.
