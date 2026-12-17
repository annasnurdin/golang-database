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
