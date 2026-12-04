# Multi-Paradigm Statistics Calculator

Mean, median, and mode of a list of integers, implemented three times to compare programming paradigms. Built for MSCS632 (Advanced Programming Languages), University of the Cumberlands.

| Language | Paradigm | File |
|----------|----------|------|
| C | Procedural | `stats.c` |
| OCaml | Functional | `stats.ml` |
| Python | Object-oriented | `stats.py` |

All three programs read integers from the command line and print the same report. With no arguments, each runs on demo data (`4 1 2 2 3 3 9`).

## Statistics

- **Mean:** the average of all values.
- **Median:** the middle value of the sorted list (average of the two middle values for even lengths).
- **Mode:** every value tied for the highest frequency. If all values occur once, the report says there is no mode.
- **Extras:** population standard deviation, range, and the sorted input.

## Requirements

- C: `gcc` (or any C11 compiler)
- OCaml: 4.07 or newer (`ocamlopt`)
- Python: 3.7 or newer

## Build and run

```bash
# Python
python3 stats.py 4 1 2 2 3 3 9

# C
gcc -Wall -Wextra -std=c11 -o stats stats.c -lm
./stats 4 1 2 2 3 3 9

# OCaml
ocamlopt stats.ml -o stats_ml
./stats_ml 4 1 2 2 3 3 9
```

Run any program with no arguments to use the demo data. Non-integer input prints an error and exits with status 1.

## Example output

```
$ python3 stats.py 4 1 2 2 3 3 9
Input:   [4, 1, 2, 2, 3, 3, 9]
Sorted:  [1, 2, 2, 3, 3, 4, 9]
Mean:    3.43
Median:  3.00
Mode:    [2, 3] (each appears 2 times)
Std dev: 2.44
Range:   1 to 9
```

```
$ python3 stats.py 1 2 3 4
Input:   [1, 2, 3, 4]
Sorted:  [1, 2, 3, 4]
Mean:    2.50
Median:  2.50
Mode:    none (every value occurs once)
Std dev: 1.12
Range:   1 to 4
```

The C and OCaml programs print identical output for the same input.

## Design notes

**C (procedural).** A single file of standalone functions operating on a heap-allocated `int` array. Sorting is a hand-written insertion sort, and mode is found by counting runs in the sorted array. Every `malloc` has a matching `free`, including on error paths. Failures are reported through return codes and `NULL` pointers.

**OCaml (functional).** No mutable state. Counts are built with `List.fold_left` into an immutable `Map`, and mode is extracted with `filter` and `map`. `mean` and `median` return `option` values so empty input must be handled by the caller.

**Python (object-oriented).** A `StatisticsCalculator` class stores a defensive copy of the data, sorts once, and exposes one method per statistic. Mode uses a dictionary of counts. Invalid input raises exceptions.

## Known limitations

- The C insertion sort is O(n²), and OCaml's `List.nth` makes the median lookup O(n). Both are fine for the small lists this project targets.
- Sums use `long long` in C and arbitrary-precision integers in Python, but OCaml uses native 63-bit integers, so extremely large inputs could overflow there.