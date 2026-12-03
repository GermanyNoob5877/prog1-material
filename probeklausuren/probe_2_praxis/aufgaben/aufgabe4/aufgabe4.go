package aufgabe4

/* AUFGABENSTELLUNG: Vervollständigen Sie die unten stehende Funktion.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// ElementSums erwartet zwei int-Listen l1 und l2.
// Sie liefert eine Liste, die an jeder Position
// jeweils die Summe der beiden Elemente enthält.
//
// Annahmen für die Berechnung:
// Falls eine Liste kürzer ist als die andere, soll für die Berechnung der
// hinteren Werte ihr letztes Element verwendet werden.
// Für leere Listen soll für die Berechnung ggf. 0 verwendet werden.
func ElementSums(l1, l2 []int) []int {
	Ergebnisse := []int{}

	if len(l1) >= len(l2) {
		for i := range len(l1) {
			if len(l2) <= i {
				Ergebnisse = append(Ergebnisse, l1[i]+l2[len(l2)-1])
			} else {
				Ergebnisse = append(Ergebnisse, l1[i]+l2[i])
			}
		}
	} else {
		for i := range len(l2) {
			if len(l1) <= i {
				Ergebnisse = append(Ergebnisse, l2[i]+l1[len(l1)-1])
			} else {
				Ergebnisse = append(Ergebnisse, l1[i]+l2[i])
			}
		}
	}

	return Ergebnisse
}
