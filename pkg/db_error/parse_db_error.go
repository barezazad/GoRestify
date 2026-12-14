package db_error

import (
	"errors"
	"strings"

	"GoRestify/pkg/pkg_err"
	"GoRestify/pkg/utils"
	"GoRestify/pkg/validator"

	"gorm.io/gorm"
)

// Parse is an internal method for generate proper database error
func Parse(err error, entity string, action validator.Action) error {

	switch {

	// in case there is no error
	case err == nil:
		err = nil

		// record not found
	case errors.Is(err, gorm.ErrRecordNotFound):

		err = pkg_err.Take(err, "E1057706").
			Message(pkg_err.RecordNotFoundInX, entity).Custom(pkg_err.BadRequestErr).Build()

		// duplicate error (MySQL "Duplicate entry" and PostgreSQL "duplicate key")
	case strings.Contains(strings.ToUpper(err.Error()), "DUPLICATE"):

		field := duplicateField(err)

		err = pkg_err.AddInvalidParam(err, field, pkg_err.XIsAlreadyExist, field)
		err = pkg_err.Take(err, "E1084012").
			Message(pkg_err.XIsUnique, field).Custom(pkg_err.DuplicateErr).Build()

		// unknown column error
	case strings.Contains(strings.ToUpper(err.Error()), "UNKNOWN COLUMN"),
		strings.Contains(strings.ToUpper(err.Error()), "COLUMN") && strings.Contains(strings.ToUpper(err.Error()), "DOES NOT EXIST"):

		err = pkg_err.Take(err, "E1090487").
			Message(pkg_err.ValidationForXFailedInX, entity, action).
			Custom(pkg_err.ValidationFailedErr).Build()

		// foreign key error
	case strings.Contains(strings.ToUpper(err.Error()), "FOREIGN"):
		field := foreignKeyField(err)

		switch action {
		case validator.Create:
			err = pkg_err.Take(err, "E1035604").
				Message(pkg_err.CheckThisXField, field).
				Custom(pkg_err.ForeignErr).Build()
		default:
			err = pkg_err.Take(err, "E1063447").
				Message(pkg_err.ItHasRelationWithSomeElementSoItIsNotX, action).
				Custom(pkg_err.ForeignErr).Build()
		}

		// default
	default:
		err = pkg_err.Take(err, "E1053857").
			Message(pkg_err.BadRequestForXInX, entity, action).
			Custom(pkg_err.BadRequestErr).Build()
	}

	return err
}

// duplicateField reads the column from a MySQL key or a PostgreSQL constraint message.
// uni_base_cities_name on base_cities becomes name.
func duplicateField(err error) string {
	msg := err.Error()
	if col := keyList(msg); col != "" {
		return col
	}

	key := ""
	if strings.Contains(strings.ToLower(msg), "for key") {
		key = utils.RegexFindBetweenTwoPattern(`for key`, ``, msg)
		key = strings.ReplaceAll(key, "'", "")
		key = strings.TrimSpace(key)
	} else if rest, ok := quotedAfter(msg, `constraint "`); ok {
		key = rest
	}
	return columnFromDuplicateKey("", key)
}

// columnFromDuplicateKey turns uni_table_column into column when the table is known.
func columnFromDuplicateKey(table, key string) string {
	key = strings.Trim(key, "`\"' ")
	if key == "" {
		return ""
	}

	if i := strings.LastIndex(key, "."); i >= 0 {
		embedded := strings.Trim(key[:i], "`\"' ")
		key = strings.Trim(key[i+1:], "`\"' ")
		if j := strings.LastIndex(embedded, "."); j >= 0 {
			embedded = embedded[j+1:]
		}
		if embedded != "" {
			table = embedded
		}
	}

	for _, prefix := range []string{"uni_" + table + "_", "idx_" + table + "_", table + "_"} {
		if table == "" || len(key) <= len(prefix) {
			continue
		}
		if strings.HasPrefix(strings.ToLower(key), strings.ToLower(prefix)) {
			column := strings.TrimSuffix(key[len(prefix):], "_key")
			if column != "" {
				return column
			}
		}
	}
	return key
}

// keyList reads the column list from a PostgreSQL detail: Key (name)=(value) already exists.
func keyList(detail string) string {
	const marker = "Key ("
	i := strings.Index(detail, marker)
	if i < 0 {
		return ""
	}
	rest := detail[i+len(marker):]
	j := strings.Index(rest, ")")
	if j <= 0 {
		return ""
	}
	return strings.Trim(rest[:j], `"' `)
}

func quotedAfter(msg, marker string) (string, bool) {
	i := strings.Index(strings.ToLower(msg), strings.ToLower(marker))
	if i < 0 {
		return "", false
	}
	rest := msg[i+len(marker):]
	j := strings.Index(rest, `"`)
	if j < 0 {
		return "", false
	}
	return rest[:j], true
}

// foreignKeyField reads the column from a MySQL or PostgreSQL foreign-key error.
// fk_base_cities_base_regions_region_id becomes region_id.
func foreignKeyField(err error) string {
	msg := err.Error()
	if col := mysqlForeignColumn(msg); col != "" {
		return col
	}
	if col := keyList(msg); col != "" {
		return col
	}

	table, _ := quotedAfter(msg, `on table "`)
	constraint, _ := quotedAfter(msg, `constraint "`)
	return columnFromForeignKey(table, constraint)
}

func mysqlForeignColumn(msg string) string {
	const mysqlKey = "FOREIGN KEY ("
	i := strings.Index(msg, mysqlKey)
	if i < 0 {
		return ""
	}
	rest := msg[i+len(mysqlKey):]
	j := strings.Index(rest, ")")
	if j < 0 {
		return ""
	}
	return strings.Trim(rest[:j], "`\" ")
}

// columnFromForeignKey reads the child column from fk_{table}_{ref}_{column}.
func columnFromForeignKey(table, constraint string) string {
	constraint = strings.Trim(constraint, "`\"' ")
	table = strings.Trim(table, "`\"' ")
	if constraint == "" {
		return ""
	}

	name := constraint
	if table != "" {
		prefix := "fk_" + table + "_"
		if strings.HasPrefix(strings.ToLower(name), strings.ToLower(prefix)) && len(name) > len(prefix) {
			name = name[len(prefix):]
		}
	}
	if strings.HasSuffix(name, "_id") {
		head := name[:len(name)-len("_id")]
		if i := strings.LastIndex(head, "_"); i >= 0 {
			return head[i+1:] + "_id"
		}
		return name
	}

	i := strings.Index(name, "_id")
	if i <= 0 {
		return ""
	}
	end := i + len("_id")
	if end < len(name) && name[end] != '_' {
		return ""
	}
	head := name[:i]
	if start := strings.LastIndex(head, "_"); start >= 0 {
		return name[start+1 : end]
	}
	return name[:end]
}
