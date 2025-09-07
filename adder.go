package adder

import "golang.org/x/exp/constraints"


type Number interface{
	constraints.Integer | constraints.Float
}

// Add receives two a, b ints and return the sum
//
// Check https://www.mathsisfun.com/numbers/addition.html if you don't know how to add lol
func Add[N Number](a, b N) N {
	return a + b
}
