package model

// Table represents the metadata of a database table.

type Table struct {

Name    string   `json:"name"`

Columns []Column `json:"columns"`

}

// Column represents a column in a database table.

type Column struct {

Name string `json:"name"`

Type string `json:"type"`

}