# genddl
Generate RDB DDL by go struct

## Install

Add genddl to your module as a tool:

```
$ go get -tool github.com/mackee/go-genddl/cmd/genddl
```

Or install the command:

```
$ go install github.com/mackee/go-genddl/cmd/genddl@latest
```

## Example

Look [example](https://github.com/mackee/go-genddl/blob/master/_example) sources.

## Usage

### 1. Write schema struct.

```go

//go:generate go tool genddl -outpath=./mysql.sql -driver=mysql

//genddl:table person
type Person struct { //=> CREATE TABLE `person` (
	ID uint64 `db:"id,primarykey,autoincrement"` //=> `id`            BIGINT unsigned NOT NULL PRIMARY KEY AUTO_INCREMENT,
	Name string `db:"name,unique"`               //=> `name`          VARCHAR(191) NOT NULL UNIQUE,
	Age uint32 `db:"age,null"`                   //=> `age`           INTEGER unsigned NULL,
	UserCode string `db:"usercode"`              //=> `usercode`      VARCHAR(191) NOT NULL,
	Type uint32 `db:"type"`                      //=> `type`          INTEGER unsigned NOT NULL,
	TeamID uint64 `db:"team_id"`                 //=> `team_id`       BIGINT unsigned NOT NULL,
	CreatedAt time.Time `db:"created_at"`        //=> `created_at`    DATETIME NOT NULL
}
```

Default `NOT NULL`. You can add tag `null` if you want nullable column.

### 2. Run `go generate`

```
$ ls
person.go
$ go generate
$ ls
mysql.sql person.go
```

## Other Features

### Indexes

If you want to set indexes, write method for schema struct. It name must be `_schemaIndex`.

Example:
```go
import (
	"github.com/mackee/go-genddl/index"
)

//genddl:table team
type Team struct { ... }

//genddl:table person
type Person struct { ... }

func (s Person) _schemaIndex(methods index.Methods) []index.Definition {
	return []index.Definition{
		methods.PrimaryKey(s.ID, s.CreatedAt),  //=> PRIMARY KEY (`id`, `created_at`),
		methods.Unique(s.UserCode, s.Type),     //=> UNIQUE (`usercode`, `type`),
		methods.ForeignKey(s.TeamID, Team{}.ID, index.ForeignKeyDeleteCascade, index.ForeignKeyUpdateSetDefault),
		    //=> FOREIGN KEY (`team_id`) REFERENCES team(`id`) ON DELETE CASCADE ON UPDATE SET DEFAULT
		methods.ForeignKey(
			index.Columns(s.OrganizationID, s.TeamID),
			index.Columns(Team{}.OrganizationID, Team{}.ID),
			index.ForeignKeyDeleteNoAction,
		),
		    //=> FOREIGN KEY (`organization_id`, `team_id`) REFERENCES `team`(`organization_id`, `id`) ON DELETE NO ACTION
		methods.Complex(s.Age, s.Name),         //=> CREATE INDEX person_age_name (`age`, `name`);
	}
}
```

When foreign keys are written inside `CREATE TABLE`, tables are emitted parent-first so each referenced table is created before the tables that reference it. Foreign keys that form a cycle cannot be ordered this way; use `-outerforeignkey` for them.

### CLI Options

```
Usage of genddl:
  -driver string
        target driver name. support mysql, pg, sqlite3, duckdb (default "mysql")
  -foreignkeyname
        Provides a name for the definition of a foreign-key.
  -innerindex
        Placement of index definition. If specified, indexes are defined inside CREATE TABLE.
  -outerforeignkey
        Placement of foreign key definition. If specified, foreign keys are defined at the end of the DDL file.
  -outeruniquekey
        Placement of unique key definition. If specified, unique keys are defined outside CREATE TABLE.
  -outpath string
        schema target path (required)
  -schemadir string
        schema declaration directory (default: the directory of the file with the go:generate directive)
  -tablecollate string
        Provides a collate for the definition of tables.
  -uniquename
        Provides a name for the definition of a unique index.
  -version
        Print the version and exit.
  -withoutdroptable
        If specified, the DDL file does not contain DROP TABLE statements.
```

If genddl fails, it leaves the existing output file unchanged.

## Compatibility

From v1.0.0, genddl follows [semantic versioning](https://semver.org/). The public API is the `genddl` command, the struct annotations and tags, and the `github.com/mackee/go-genddl/index` package. Everything under `internal` can change at any time.
