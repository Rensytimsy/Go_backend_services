# Packages in golang
Every file in golang belong to a package eg Package main, which is the starting and execution point of go programs.

## import "fmt"
Used to print/log details on the terminal

## variable hold one data type
example int, bool, float64 and string

## variable types
var, const


math.Round(x) to get a value rounded to the nearest 10 since 9.999 is not equal to 10 but 9
[]rune("string") when needed to count human characters
strings.TrimSpace
strings.Builder
range iterates/walks through a collection and returns index and element

## formatting strings
%s - strings
%d - digits
%f - floats
%v - values
%q - quotes


## Error handling
Go has no Exception.
As a dev use the returned answers or answer to determine what you want
reported as an error.
nil -> it worked not-nil -> it did not work


## Arrays in go
arr = append(arr, value)
declare and array -> type[]{values}
e.g string[]{'h', 'e', 'l', 'l', 'o'}

Slice exact values -> arr[1:3]

# Data structures in golang

## Slice
Go has two ordered collections:
    - An array's length is part of it's type and can never change;
    - A struct is a growable view into an array.
## Map
stores values in a key value pair manner (key:value), and retrive the values
using the key, takes O(1) time complexity.
make(map[string]int) -> to make a new map with key value pairs "hello":1 
values insertions is randomized

## Structs / Stack
A struct holds different parts of the same thing/one thing.
    - Groups multiple related variable names called fields or members under a single name
    - type NAME struct defines the grouped types of a structure, with field types and values
