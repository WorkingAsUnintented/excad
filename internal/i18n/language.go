// Package i18n keeps language selection local to the current session.
package i18n

import (
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"regexp/syntax"
)

type Language string

const (
	English Language = "en"
	French  Language = "fr"
)

// The zero value also uses English.
func (l Language) Text(en, fr string) string {
	if l == French {
		return fr
	}
	return en
}

func (l Language) Toggle() Language {
	if l == French {
		return English
	}
	return French
}

// Keep diagnostics translatable until they are actually displayed.
type diagnostic struct {
	error
	french error
}

func (d diagnostic) Unwrap() error { return d.error }
func NewError(en, fr string) error {
	return diagnostic{errors.New(en), errors.New(fr)}
}
func Errorf(en, fr string, args ...any) error {
	return diagnostic{fmt.Errorf(en, args...), fmt.Errorf(fr, args...)}
}
func (l Language) ErrorText(err error) string {
	if l == French {
		switch err {
		case gzip.ErrHeader:
			return "en-tête gzip invalide"
		case gzip.ErrChecksum:
			return "somme de contrôle gzip incorrecte"
		case io.ErrUnexpectedEOF:
			return "fin de fichier inattendue"
		case io.EOF:
			return "fin de fichier"
		}
		switch e := err.(type) {
		case diagnostic:
			return e.french.Error()
		case *fs.PathError:
			switch {
			case errors.Is(e, fs.ErrNotExist):
				return e.Path + " · fichier ou répertoire introuvable"
			case errors.Is(e, fs.ErrPermission):
				return e.Path + " · accès refusé"
			}
		case *syntax.Error:
			reason := regexReasons[e.Code]
			if reason == "" {
				reason = "syntaxe non reconnue"
			}
			return fmt.Sprintf("Expression régulière invalide · %s · %s", reason, e.Expr)
		}
	}
	return err.Error()
}

var regexReasons = map[syntax.ErrorCode]string{
	syntax.ErrInvalidCharClass:      "classe de caractères invalide",
	syntax.ErrInvalidCharRange:      "plage de caractères invalide",
	syntax.ErrInvalidEscape:         "séquence d’échappement invalide",
	syntax.ErrInvalidNamedCapture:   "capture nommée invalide",
	syntax.ErrInvalidPerlOp:         "syntaxe Perl invalide ou non prise en charge",
	syntax.ErrInvalidRepeatOp:       "répétition imbriquée invalide",
	syntax.ErrInvalidRepeatSize:     "nombre de répétitions invalide",
	syntax.ErrInvalidUTF8:           "UTF-8 invalide",
	syntax.ErrMissingBracket:        "crochet ] manquant",
	syntax.ErrMissingParen:          "parenthèse ) manquante",
	syntax.ErrMissingRepeatArgument: "argument de répétition manquant",
	syntax.ErrTrailingBackslash:     "barre oblique inverse finale",
	syntax.ErrUnexpectedParen:       "parenthèse ) inattendue",
	syntax.ErrNestingDepth:          "trop de niveaux imbriqués",
	syntax.ErrLarge:                 "expression trop longue",
}
