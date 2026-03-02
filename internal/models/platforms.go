package models

type Platform struct {
	Code  string `db:"p.code"`
	Token string `db:"p.token"`
	Path  string `db:"p.path"`
	Model string `db:"p.model"`
}
