package aufgabe6

/*
AUFGABENSTELLUNG: Vervollständigen Sie die hier definierte Funktion.
MAX. PUNKTE: 10
*/

// SymmetricDifference erwartet zwei int-Listen l1 und l2.
// Die Funktion liefert eine int-Liste mit den Elementen,
// die in einer, aber nicht in beiden Listen vorhanden sind.
//
// Die Elemente kommen dabei in der gleichen Reihenfolge vor, wie in den
// Ursprungslisten, mehrfach vorkommende Elemente werden entsprechend wiederholt.
// Die Elemente aus l1 kommen vor denen aus l2 in der Ergebnisliste vor.
func SymmetricDifference(l1, l2 []int) []int {
	Ausgabe := []int{}

	for i := range len(l1) {
		Pruefer := true
		for j := range len(l2) {
			if l1[i] == l2[j] {
				Pruefer = false
			}
		}
		if Pruefer == true {
			Ausgabe = append(Ausgabe, l1[i])
		}
	}

	for i := range len(l2) {
		Pruefer := true
		for j := range len(l1) {
			if l2[i] == l1[j] {
				Pruefer = false
			}
		}
		if Pruefer == true {
			Ausgabe = append(Ausgabe, l2[i])
		}
	}

	return Ausgabe
}
