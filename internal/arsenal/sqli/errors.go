package sqli

// ErrorFingerprint maps a SQL error substring to the database that emits it.
type ErrorFingerprint struct {
	Pattern  string
	Database Database
}

// ErrorFingerprints is searched case-insensitively against HTTP response bodies.
var ErrorFingerprints = []ErrorFingerprint{
	{"you have an error in your sql syntax", DatabaseMySQL},
	{"mysql_fetch", DatabaseMySQL},
	{"mysqlsyntaxerrorexception", DatabaseMySQL},
	{"warning: mysql_", DatabaseMySQL},
	{"supplied argument is not a valid mysql", DatabaseMySQL},
	{"mysql server version for the right syntax", DatabaseMySQL},
	{"pg_query()", DatabasePostgres},
	{"psqlexception", DatabasePostgres},
	{"unterminated quoted string", DatabasePostgres},
	{"syntax error at or near", DatabasePostgres},
	{"error: invalid input syntax", DatabasePostgres},
	{"pg_exec() failed", DatabasePostgres},
}
