package splitviewdb

import (
	"errors"
	"fmt"
	"strings"

	gormdb "gorm.io/gorm"
)

const chunkRows = 20000

func copyInChunks(
	tx *gormdb.DB,
	c Copy,
	list string,
	total int64,
	report func(detail string),
) error {
	key, err := chunkKey(tx, c.Table)
	if err != nil {
		return err
	}
	after := []any{}
	for done := int64(0); done < total; {
		upTo, err := chunkEnd(tx, c.Table, key, after)
		if err != nil {
			return err
		}
		if err := copyChunk(tx, c.Table, list, key, after, upTo); err != nil {
			return err
		}
		after = upTo
		done = min(done+chunkRows, total)
		report(fmt.Sprintf("copied %d of %d rows", done, total))
	}
	return nil
}

func chunkKey(
	tx *gormdb.DB,
	table string,
) (
	key []string,
	err error,
) {
	var keyed []string
	query := "SELECT name FROM pragma_table_info(?, 'src') WHERE pk > 0 AND " +
		"(SELECT wr FROM pragma_table_list(?) WHERE schema = 'src') = 1 ORDER BY pk"
	if err := tx.Raw(query, table, table).Scan(&keyed).Error; err != nil {
		return nil, fmt.Errorf("%s: key of %s: %w", splitScope, table, err)
	}
	if len(keyed) == 0 {
		return []string{"rowid"}, nil
	}
	for _, name := range keyed {
		key = append(key, Quoted(name))
	}
	return key, nil
}

func chunkEnd(
	tx *gormdb.DB,
	table string,
	key []string,
	after []any,
) (
	upTo []any,
	err error,
) {
	columns := strings.Join(key, ", ")
	where, args := chunkRange(key, after, nil)
	query := "SELECT " + columns + " FROM src." + Quoted(table) + where +
		" ORDER BY " + columns + " LIMIT 1 OFFSET ?"
	found, err := tx.Raw(query, append(args, chunkRows-1)...).Rows()
	if err != nil {
		return nil, fmt.Errorf("%s: chunk of %s: %w", splitScope, table, err)
	}
	defer func() { err = errors.Join(err, found.Close()) }()
	if !found.Next() {
		return nil, found.Err()
	}
	upTo = make([]any, len(key))
	targets := make([]any, len(key))
	for i := range upTo {
		targets[i] = &upTo[i]
	}
	if err := found.Scan(targets...); err != nil {
		return nil, fmt.Errorf("%s: chunk of %s: %w", splitScope, table, err)
	}
	return upTo, nil
}

func copyChunk(
	tx *gormdb.DB,
	table string,
	list string,
	key []string,
	after []any,
	upTo []any,
) error {
	where, args := chunkRange(key, after, upTo)
	name := Quoted(table)
	insert := "INSERT OR IGNORE INTO main." + name + " (" + list + ") SELECT " + list + " FROM src." + name + where
	if err := tx.Exec(insert, args...).Error; err != nil {
		return fmt.Errorf("%s: copy %s: %w", splitScope, table, err)
	}
	return nil
}

func chunkRange(
	key []string,
	after []any,
	upTo []any,
) (
	where string,
	args []any,
) {
	row := "(" + strings.Join(key, ", ") + ")"
	marks := "(" + strings.TrimSuffix(strings.Repeat("?, ", len(key)), ", ") + ")"
	terms := []string{"true"}
	if len(after) > 0 {
		terms = append(terms, row+" > "+marks)
		args = append(args, after...)
	}
	if len(upTo) > 0 {
		terms = append(terms, row+" <= "+marks)
		args = append(args, upTo...)
	}
	return " WHERE " + strings.Join(terms, " AND "), args
}
