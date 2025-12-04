# Advent of Code 2025 Solutions

This year I am solving the Advent of Code 2025 challenges with help of Go.

Solutions are organized by day in the `solutions` directory. Each day's solution is in its own subdirectory, named `dayX`, where `X` is the day number.

## Solutions

### Day 1

In first part, we have to iterate through a list of instructions and count how many times dial points to a specific number - in this case, the number 0.

### Day 2

We have to iterate over a list of ranges - from a to b. In first part, find all of the numbers that have even number of digits and if split in half, first half equals to the second half - calculate their sum.

For second part, we have to find factors of length of each number, split number into parts of size equal to each factor and check if all parts are equal. If so, add number to the sum.

### Day 3

We have to find a maximum number that can be formed by digits in a string - in first part, `length` of number is 2, in second part - 12. To solve this, we iterate over a range of `0..length`, finding a maximum digit for each position. On each iteration, we are starting from the previous maximum digit index and cutting a tail of the string, leaving enough characters to fill remaining positions.

First, I wanted implement a solution for 2, but then I realized that second part will most probably require solution for arbitraty length, so I implemented it right away. Pretty easy.

### Day 4

We have to iterate over a grid of `.` and `@` characters, and counting those `@`, that have no more than 4 adjacent `@` characters (horizontally, vertically and diagonally). Done via nested loops.