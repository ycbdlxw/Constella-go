package models

// TableAttribute represents the metadata for a table.

type TableAttribute struct {
    TableName    string `json:"tableName"`
    Dbtable      string `json:"dbtable"`
    Sort         string `json:"sort"`
    Functions    string `json:"functions"`
    Groupby      string `json:"groupby"`
    TableKey     string `json:"tableKey"`
    PageTitle    string `json:"pageTitle"`
    JoinStr      string `json:"joinStr"`
    DefinColumns string `json:"definColumns"`
}

// ColumnAttribute represents the metadata for a column.
type ColumnAttribute struct {
    ID           int    `json:"id"`
    DbTableName  string `json:"dbTableName"`
    Name         string `json:"name"`
    Pagename     string `json:"pagename"`
    IsShowInList int    `json:"isShowInList"`
    SearchFlag   int    `json:"searchFlag"`
    EditFlag     int    `json:"editFlag"`
    ShowType     string `json:"showType"`
    QueryType    string `json:"queryType"`
    IsRequired   int    `json:"isRequired"`
}
