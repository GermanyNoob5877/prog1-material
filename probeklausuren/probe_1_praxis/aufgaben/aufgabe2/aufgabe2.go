package aufgabe2

/*
AUFGABENSTELLUNG: Vervollständigen Sie die hier definierte Funktion.
MAX. PUNKTE: 10
*/

// ExcludeStringsBetween erwartet eine Liste und zwei Strings first und last.
// Die Funktion liefert eine Liste mit allen Elementen, die nicht zwischen first und last liegen.
// first und last sollen nicht zum Ergebnis gehören.
// Falls die Liste first oder last nicht enthält, oder falls last vor first vorkommt,
// soll die leere Liste geliefert werden.
func ExcludeStringsBetween(list []string, first, last string) []string {
	firstpos := 0
	lastpos := 0
	Ausgabe := []string{}

	for i := range len(list) {
		if list[i] == first {
			firstpos = i
		}
		if list[i] == last {
			lastpos = i
		}
	}

	for i := range len(list) {
		if i > lastpos || i < firstpos {
			Ausgabe = append(Ausgabe, list[i])
		}
	}

	if firstpos == lastpos || firstpos > lastpos {
		return []string{}
	}

	return Ausgabe
}
