package aufgabe1

/* AUFGABENSTELLUNG: Vervollständigen Sie die unten stehende Funktion.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// PrefixBelow10 erwartet eine Liste "list" von Zahlen und liefert
// die längste Teil-Liste, mit der "list" beginnt und die nur Zahlen < 10 enthält.
func PrefixBelow10(list []int) []int {
	Ausgabe := []int{}
	for i := range len(list) {
		if list[i] < 10 {
			Ausgabe = append(Ausgabe, list[i])
		} else {
			break
		}
	}
	return Ausgabe
}
