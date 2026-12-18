package ui

import (
	"fmt"
	"strings"

	a "excad/internal/analysis"
	"excad/internal/i18n"
)

// Page titles, column names and dimensions keep their original identifiers.
// Translate them only while drawing, including pages restored from history.
var englishLabels = map[string]string{
	"Accueil": "Home", "Regrouper": "Group by", "Requêtes": "Requests", "Détail": "Details",
	"Filtres actifs": "Active filters", "Colonnes": "Columns", "Lecture des fichiers": "File report",
	"Recherche texte": "Text search", "Expression régulière": "Regular expression", "Période locale": "Local time range",
	"Explorer": "Explore", "Valeurs": "Values", "Plus fréquente": "Most frequent", "Part": "Share",
	"Valeur": "Value", "Erreurs": "Errors", "% err.": "Error %", "Envoi": "Sent", "Moyenne": "Mean",
	"Réception": "Received", "Début": "Start", "Fin": "End", "Champ": "Field",
	"Domaine": "Domain", "Jour": "Day", "Heure": "Hour", "IP client": "Client IP", "Trafic": "Traffic",
	"URI sans GET": "URI without query", "URI avec GET": "URI with query", "Code HTTP": "HTTP status",
	"Famille HTTP": "Status class", "Méthode": "Method", "Référent": "Referrer", "Latence": "Latency",
	"Taille réponse": "Response size", "Motif du trafic": "Traffic reason", "Protocole": "Protocol",
	"Type de contenu": "Content type", "Hôte original": "Original host", "IP distante": "Remote IP",
	"Fichier": "File", "Reçus (o)": "Received (B)", "Envoyés (o)": "Sent (B)", "Durée": "Duration", "Horodatage": "Timestamp",
	"Erreurs 4xx/5xx": "4xx/5xx errors", "Texte": "Text", "Période": "Time range",
	"Explorer la sélection": "Explore selection", "Regrouper / statistiques": "Group by / statistics",
	"Liste chronologique": "Chronological list", "Suivre cette IP": "Follow this IP", "Regrouper par IP": "Group by IP",
	"Filtrer sur la valeur": "Filter by value", "Regrouper par ce champ JSON": "Group by this JSON field",
	"Voir / retirer les filtres": "View / remove filters", "Choisir une période": "Select time range",
	"Chercher dans le JSON": "Search JSON", "Erreurs HTTP": "HTTP errors",
	"URI avec / sans paramètres": "URIs with / without query strings", "Lire le JSON original": "View original JSON",
	"Trier par la colonne active": "Sort by active column", "Choisir les colonnes": "Choose columns",
	"Élargir la colonne": "Widen column", "Réduire la colonne": "Narrow column", "Défiler vers la gauche": "Scroll left",
	"Défiler vers la droite": "Scroll right", "Bilan de lecture": "File report", "Retour": "Back", "Quitter": "Quit",
	"Passer en anglais": "Switch to French",
}

var englishTraffic = map[string]string{
	"Humain présumé": "Likely human", "Scanner suspect": "Suspected scanner",
	"Crawler connu": "Known crawler", "Crawler IA": "AI crawler", "Non identifié": "Unidentified",
	"Chemin sensible ou tentative de traversée":         "Sensitive path or path traversal attempt",
	"Outil de scan déclaré":                             "Self-identified scanning tool",
	"Sonde de disponibilité déclarée":                   "Self-identified uptime monitor",
	"Requête de santé réussie":                          "Successful health check",
	"Robot IA déclaré":                                  "Self-identified AI crawler",
	"Robot d’indexation ou de prévisualisation déclaré": "Self-identified indexing or preview bot",
	"Automate non reconnu":                              "Unrecognized automation",
	"Navigateur avec en-tête Sec-Fetch-Mode":            "Browser with Sec-Fetch-Mode header",
	"Navigateur et référent web":                        "Browser with web referrer",
	"Navigateur demandant une page HTML":                "Browser requesting an HTML page",
	"Aucune règle applicable":                           "No matching rule",
}

func (m *Model) label(key string) string {
	return m.Text(englishLabel(key), key)
}

func englishLabel(key string) string {
	if en, ok := englishLabels[key]; ok {
		return en
	}
	return key
}

// Never apply dictionary lookups to log fields, search terms or raw JSON.
func (m *Model) value(d a.Dimension, s string) string {
	if m.Language != i18n.French {
		switch d {
		case a.Class, a.Reason:
			if !m.CustomLabels[s] {
				if en, ok := englishTraffic[s]; ok {
					return en
				}
			}
		case a.Volume:
			return strings.ReplaceAll(s, "io", "iB")
		case a.Hour:
			return strings.Replace(s, "h ", ":00 ", 1)
		}
	}
	return present(s)
}

func (m *Model) filterLabel(f a.Filter) string {
	name := m.label(f.Label)
	if f.Label == a.Errors.Label {
		return name
	}
	if f.Value == "" {
		return name + "=" + m.Text("(missing)", "(absent)")
	}
	return name + "=" + m.value(a.Dimension(f.Label), f.Value)
}

func (m *Model) count(n int, en, fr string) string {
	word := m.Text(en, fr)
	if n != 1 && !(m.Language == i18n.French && word == "IP") {
		word += "s"
	}
	return fmt.Sprintf("%d %s", n, word)
}

func (m *Model) invalidLines(n int) string {
	if n == 1 {
		return m.Text("1 invalid line", "1 ligne invalide")
	}
	return fmt.Sprintf(m.Text("%d invalid lines", "%d lignes invalides"), n)
}
