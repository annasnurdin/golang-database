package golangdatabase

import (
	"context"
	"fmt"
	"testing"
)

func TestExecSql(t *testing.T) {
	db := GetConnection()
	defer db.Close()

	ctx := context.Background()

	querysql := "INSERT INTO customer(id, name) VALUES ('annas', 'ANNAS')"
	_, err := db.ExecContext(ctx, querysql)
	if err != nil {
		panic(err)
	}

	fmt.Println("Success insert")
}

func TestQuerySql(t *testing.T) {
	db := GetConnection()
	defer db.Close()

	ctx := context.Background()

	querysql := "SELECT * FROM customer"
	rows, err := db.QueryContext(ctx, querysql)
	if err != nil {
		panic(err)
	}

	for rows.Next() {
		var id, name string
		err := rows.Scan(&id, &name) // sesuai urutan kolom
		if err != nil {
			panic(err)
		}
		fmt.Println("ID: ", id)
		fmt.Println("Name: ", name)
	}
	defer rows.Close()

}
