package briefdb

import pg "github.com/go-jet/jet/v2/postgres"

// AnyID is "col = ANY($1)" with all ids in one parameter: a list of any length (an IN list takes
// one parameter per id and Postgres stops at 65,535).
func AnyID(col pg.ColumnInteger, ids []int64) pg.BoolExpression {
	return pg.RawBool(col.TableName()+"."+col.Name()+" = ANY(#ids::bigint[])", pg.RawArgs{"#ids": ids})
}
