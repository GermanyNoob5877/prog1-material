package aufgabe4

/*
AUFGABENSTELLUNG: Vervollständigen Sie die hier definierte Funktion.
MAX. PUNKTE: 10
ZUSATZBEDINGUNG: Die Funktion muss rekursiv sein!
*/

// MaxElements erwartet zwei int-Listen und liefert eine Liste, die an jeder Position
// jeweils das größere der beiden Elemente enthält.
// Falls eine Position nur in einer Liste vorkommt, gilt dieses Element als das größere.
func MaxElements(l1, l2 []int) []int {
	Ausgabe := []int{}
	if len(l1) >= len(l2) {
		for i := range len(l1) {
			if len(l2) < i {
				Ausgabe = append(Ausgabe, l1[i])
			} else {
				if l2[i] >= l1[i] {
					Ausgabe = append(Ausgabe, l2[i])
				} else {
					Ausgabe = append(Ausgabe, l1[i])
				}
			}
		}
	} else {
		for i := range len(l2) {
			if len(l1) < i {
				Ausgabe = append(Ausgabe, l2[i])
			} else {
				if l1[i] >= l2[i] {
					Ausgabe = append(Ausgabe, l1[i])
				} else {
					Ausgabe = append(Ausgabe, l2[i])
				}
			}
		}
	}

	return Ausgabe
}
