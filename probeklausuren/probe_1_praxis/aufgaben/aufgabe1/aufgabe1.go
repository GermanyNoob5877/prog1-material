package aufgabe1

/*
AUFGABENSTELLUNG: Vervollständigen Sie die hier definierte Funktion.
MAX. PUNKTE: 10
*/

// ShortestAbc erwartet eine Liste von Strings und liefert
// das kürzeste Element, das mit der Buchstabenfolge "abc" beginnt.
// Liefert den leeren String, falls es kein solches Element gibt.
func ShortestAbc(list []string) string {
	Ausgabe := ""
	for i := range len(list) {
		if len(list[i]) >= 3 && list[i][:3] == "abc" {
			if Ausgabe == "" {
				Ausgabe = list[i]
			} else if len(Ausgabe) > len(list[i]) {
				Ausgabe = list[i]
			}
		}
	}
	return Ausgabe
}
