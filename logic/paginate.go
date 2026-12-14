package logic

var TaillesAutorisees = []int{5, 10, 15}

const TailleParDefaut = 10

type Page struct {
	Numero        int
	Taille        int
	TotalPages    int
	TotalElements int
	Debut         int
	Fin           int
	Pages         []int
	APrecedente   bool
	ASuivante     bool
}

func Paginer(total, numero, taille int) Page {
	tailleAutorisee := false
	for _, taillePossible := range TaillesAutorisees {
		if taille == taillePossible {
			tailleAutorisee = true
			break
		}
	}
	if !tailleAutorisee {
		taille = TailleParDefaut
	}

	totalPages := (total + taille - 1) / taille
	if totalPages < 1 {
		totalPages = 1
	}

	if numero < 1 {
		numero = 1
	}
	if numero > totalPages {
		numero = totalPages
	}

	debut := (numero - 1) * taille
	fin := debut + taille
	if fin > total {
		fin = total
	}

	pages := make([]int, totalPages)
	for i := range pages {
		pages[i] = i + 1
	}

	return Page{
		Numero:        numero,
		Taille:        taille,
		TotalPages:    totalPages,
		TotalElements: total,
		Debut:         debut,
		Fin:           fin,
		Pages:         pages,
		APrecedente:   numero > 1,
		ASuivante:     numero < totalPages,
	}
}
