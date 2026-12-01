"""Mean, median and mode of a list of integers (object-oriented Python).

Usage:  python3 stats.py 4 1 2 2 3 3 9      (no arguments -> demo data)
"""
import math
import sys
from typing import Dict, List


class StatisticsCalculator:
    """Holds a list of integers and exposes one method per statistic."""

    def __init__(self, data: List[int]) -> None:
        if not data:
            raise ValueError("data must contain at least one integer")
        if not all(isinstance(x, int) and not isinstance(x, bool) for x in data):
            raise TypeError("all values must be integers")
        self._data = list(data)            # defensive copy (encapsulation)
        self._sorted = sorted(self._data)  # sort once, reuse for median

    @property
    def data(self) -> List[int]:
        return list(self._data)

    def mean(self) -> float:
        return sum(self._data) / len(self._data)

    def median(self) -> float:
        n = len(self._sorted)
        mid = n // 2
        if n % 2 == 1:
            return float(self._sorted[mid])
        return (self._sorted[mid - 1] + self._sorted[mid]) / 2

    def _frequencies(self) -> Dict[int, int]:
        counts: Dict[int, int] = {}
        for x in self._data:
            counts[x] = counts.get(x, 0) + 1
        return counts

    def mode(self) -> List[int]:
        """Every value tied for the highest frequency, in ascending order."""
        counts = self._frequencies()
        top = max(counts.values())
        return sorted(v for v, c in counts.items() if c == top)

    # --- extras beyond the required three ---
    def std_dev(self) -> float:
        m = self.mean()
        return math.sqrt(sum((x - m) ** 2 for x in self._data) / len(self._data))

    def value_range(self) -> tuple:
        return self._sorted[0], self._sorted[-1]

    def summary(self) -> str:
        modes = self.mode()
        top = self._frequencies()[modes[0]]
        mode_text = ("none (every value occurs once)" if top == 1
                     else f"{modes} (each appears {top} times)")
        lo, hi = self.value_range()
        return "\n".join([
            f"Input:   {self._data}",
            f"Sorted:  {self._sorted}",
            f"Mean:    {self.mean():.2f}",
            f"Median:  {self.median():.2f}",
            f"Mode:    {mode_text}",
            f"Std dev: {self.std_dev():.2f}",
            f"Range:   {lo} to {hi}",
        ])


def main(argv: List[str]) -> int:
    if len(argv) == 1:
        print("(no arguments given - using demo data)")
        values = [4, 1, 2, 2, 3, 3, 9]
    else:
        try:
            values = [int(a) for a in argv[1:]]
        except ValueError as err:
            print(f"Error: {err}", file=sys.stderr)
            return 1
    print(StatisticsCalculator(values).summary())
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv))