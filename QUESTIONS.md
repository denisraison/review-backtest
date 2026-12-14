# Questions

## 1. What is the largest `--months`? (task 1)

The review asked for a bound and the spec gives none. Over it is a bad argument (exit 2).

- **a.** 24. (built)
- **b.** 12, twice the default.
- **c.** 60.

Recommendation: **a**. It leaves room to look well past the default 6 months, and a mistyped value cannot start a fetch of years.
