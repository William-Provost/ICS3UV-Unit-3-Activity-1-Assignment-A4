/**
 * @author William Provost
 * @version 1.0.0
 * @date 2025-11-05
 * @fileoverview This program displays and calculates the average of three numbers: 56.9, 89.7, and 90.2.
*/

package main

import "fmt"

func main() {
	// initialize numbers as constants
	const NUM1 float64 = 56.9
	const NUM2 float64 = 89.7
	const NUM3 float64 = 90.2

	// INPUT - none

	// PROCESS
	// calculate the average
	average := (NUM1 + NUM2 + NUM3) / 3

	// OUTPUT
	// display the result
	fmt.Println("The average of", NUM1, ",", NUM2, ", and", NUM3, "is", average, ".")

	fmt.Println("Done.")
}
