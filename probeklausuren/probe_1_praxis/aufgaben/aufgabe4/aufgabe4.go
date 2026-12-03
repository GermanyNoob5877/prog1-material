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
	if len(l1) >= len(l2) { //Ist l1 die längere Liste?
		for i := range len(l1) {
			if len(l2) <= i { //Ist l2 kleiner als i und somit "aufgebraucht", dann l1[i] in Ausgabe
				Ausgabe = append(Ausgabe, l1[i])
			} else { //Ist l2 länger oder gleichlang wie i, dann Vergleich der Werte an Stelle i
				if l2[i] >= l1[i] {
					Ausgabe = append(Ausgabe, l2[i])
				} else {
					Ausgabe = append(Ausgabe, l1[i])
				}
			}
		}
	} else { // ist l2 die längere Liste?
		for i := range len(l2) {
			if len(l1) <= i { //Ist l1 kleiner als i und somit "aufgebraucht", dann l2[i] in Ausgabe
				Ausgabe = append(Ausgabe, l2[i])
			} else { //Ist l1 länger ode rgleichlang wie i, dann Vergleich der Werte an Stelle i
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
