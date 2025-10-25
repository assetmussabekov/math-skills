# Math Skills Project

A program that calculates basic statistical measures (Average, Median, Variance, and Standard Deviation) from a dataset provided in a text file.

## Description

This program reads numerical data from a text file, where each line contains a single number, and calculates the following statistical measures:
- Average (mean) of the dataset
- Median value
- Variance
- Standard Deviation

All results are rounded to the nearest integer for output.

## Requirements

- A text file containing numerical data (one number per line)
- Programming language of your choice with capabilities to:
  - Read from files
  - Parse strings to numbers
  - Perform mathematical calculations

## Usage

Depending on your chosen programming language, the program can be run using commands similar to:

```bash
# For Go
go run your-program.go data.txt


# Using the provided script
./bin/math-skills
# or
./run.sh math-skills
```

## Input Format

The input file should contain numbers, one per line:
```
189
113
121
114
145
110
...
```

## Output Format

The program will output the calculated statistics in the following format:
```
Average: <value>
Median: <value>
Variance: <value>
Standard Deviation: <value>
```

## Mathematical Formulas

1. **Average (Mean)**: 
   - Sum of all values divided by the count of values
   - `μ = (Σx) / n`

2. **Median**: 
   - Middle value when data is sorted
   - For even number of values, average of two middle values

3. **Variance**: 
   - Average of squared differences from the mean
   - `σ² = Σ(x - μ)² / n`

4. **Standard Deviation**: 
   - Square root of variance
   - `σ = √(σ²)`

## Testing

The program will be tested against a reference implementation that:
1. Creates a random dataset
2. Calculates the statistics
3. Compares the results with your program's output


## Learning Objectives

This project covers fundamental concepts in statistics and mathematics:
- Understanding and implementing basic statistical measures
- Working with mathematical formulas in programming
- File I/O operations
- Data parsing and processing
