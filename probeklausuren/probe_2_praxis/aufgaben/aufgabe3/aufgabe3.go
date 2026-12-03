package aufgabe3

import (
	"math"
)

/* AUFGABENSTELLUNG: Vervollständigen Sie die unten stehende Funktion.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// CountSquares erwartet eine Liste von Zahlen.
// CountSquares liefert die Anzahl der Quadratzahlen in der Liste.
func CountSquares(list []int) int {
	counter := 0
	for _, i := range list {
		root := int(math.Sqrt(float64(i)))
		if root*root == i {
			counter++
		}
	}
	return counter
}
