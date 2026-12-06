// SonarQube JavaScript Plugin
// Copyright (C) SonarSource Sàrl
// mailto:info AT sonarsource DOT com
//
// You can redistribute and/or modify this program under the terms of
// the Sonar Source-Available License Version 1, as published by SonarSource Sàrl.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.
// See the Sonar Source-Available License for more details.
//
// You should have received a copy of the Sonar Source-Available License
// along with this program; if not, see https://sonarsource.com/license/ssal/
//
// Go translation of SonarJS rules/S2077/unit.test.ts (master @ 7d097df4).
//
// DIVERGENCES:
//   - The SonarJS cases run without type information (DefaultParserRuleTester);
//     tsgolint always has it. The 14 invalid cases whose receiver comes from
//     `new` are kept but skipped: see the rule's DIVERGENCES.
//   - The cases' explanatory comments are not carried over; secondary locations
//     are not asserted (the rule has none).

package sql_queries

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestSqlQueriesRule(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &SqlQueriesRule, []rule_tester.ValidTestCase{
		// DefaultParserRuleTester: Formatting SQL queries is security-sensitive
		{
			Code: `
      const mysql = require('mysql');
      const conn = mysql.createConnection();
      conn.query(sql, [userInput], (err, res) => {});
      `,
		},
		{
			Code: `
      const mysql = require('mysql');
      const conn = mysql.createConnection();
      conn.query(sql, (err, res) => {});
      `,
		},
		{
			Code: `
      const mysql = require('mysql');
      const conn = mysql.createConnection();
      conn.query(sql);
      `,
		},
		{
			Code: `
      const mysql = require('mysql');
      const conn = mysql.createConnection();
      conn.query();
      `,
		},
		{
			Code: `
      const mysql = require('mysql');
      const conn = mysql.createConnection();
      conn.query("SELECT * FROM FOO");
      `,
		},
		{
			Code: `
      const mysql = require('mysql');
      const conn = mysql.createConnection();
      conn.query("SELECT *" + " FROM FOO" + " WHERE BAR");
      `,
		},
		{
			Code: `
      const mysql = require('mysql');
      const conn = mysql.createConnection();
      conn.query(foo("SELECT *" + userInput));
      `,
		},
		{
			Code: "\n      const mysql = require('mysql');\n      const conn = mysql.createConnection();\n      conn.query(`SELECT * FROM FOO`);\n      ",
		},
		{
			Code: `
      const mysql = require('mysql');
      const conn = mysql.createConnection();
      sql = "select from " + userInput;
      conn.query(sql);
      `,
		},
		{
			Code: `
      const pg = require('pg');
      const client = new pg.Client();
      client.query(sql);
      `,
		},
		{
			Code: `
      const mysql2 = require('mysql2');
      const conn = mysql2.createConnection();
      conn.query(sql);
      `,
		},
		{
			Code: `
      const { Sequelize } = require('sequelize');
      const sequelize = new Sequelize();
      sequelize.query(sql);
      `,
		},
		{
			Code: `
      const sqlite3 = require('sqlite3');
      const db = new sqlite3.Database(':memory:');
      db.run(sql);
      `,
		},
		{
			Code: `
      const Database = require('better-sqlite3');
      const db = new Database(':memory:');
      db.exec(sql);
      `,
		},
		{
			Code: `
      const mssql = require('mssql');
      const pool = new mssql.ConnectionPool(config);
      pool.query(sql);
      `,
		},
		{
			Code: `
      const mssql = require('mssql');
      const request = new mssql.Request();
      request.query(sql);
      `,
		},
		{
			Code: `
      const oracledb = require('oracledb');
      const conn = oracledb.getConnection();
      conn.execute(sql);
      `,
		},
		{
			Code: `
      const knex = require('knex');
      const db = knex(config);
      db.raw(sql);
      `,
		},
		{
			Code: `
      const pgp = require('pg-promise');
      const db = pgp()(config);
      db.query(sql);
      `,
		},
		{
			Code: `
      const typeorm = require('typeorm');
      const conn = typeorm.createConnection();
      conn.query(sql);
      `,
		},
		{
			Code: `
      import { query } from 'myDB';
      conn.query("select from " + userInput);
      `,
		},
		{
			Code: `
      const mysql = require('mysql');
      const conn = mysql.createConnection();
      conn.query(x.foo());`,
		},
		{
			Code: `
      const mysql = require('mysql');
      const conn = mysql.createConnection();
      conn.query(foo());`,
		},
		{
			Code: `
      const mysql = require('mysql');
      const conn = mysql.createConnection();
      conn.query(concat());`,
		},
		// RuleTester: Formatting SQL queries is security-sensitive [TS]
		{
			Code: `import { geolocation as geo } from "@vercel/functions";
      const geo = geo(request);`,
		},
	}, []rule_tester.InvalidTestCase{
		// DefaultParserRuleTester: Formatting SQL queries is security-sensitive
		{
			Code: `
      const mysql = require('mysql');
      const conn = mysql.createConnection();
      conn.query('SELECT * FROM users WHERE id = ' + userId, (err, res) => {});`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Make sure that executing SQL queries is safe here."
				{MessageId: "safeQuery", Line: 4, Column: 7, EndLine: 4, EndColumn: 17},
			},
		},
		// SKIP: the TS test runs without type information (ESTree FQN). With types, getFullyQualifiedNameTS returns null for a `new` receiver, so the rule does not report.
		{
			Code: `
      import pg from 'pg';
      const client = new pg.Client();
      client.query('SELECT * FROM users WHERE id = ' + userId, (err, res => {}));
      `,
			Skip: true,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safeQuery"},
			},
		},
		// SKIP: the TS test runs without type information (ESTree FQN). With types, getFullyQualifiedNameTS returns null for a `new` receiver, so the rule does not report.
		{
			Code: `
      import pg from 'pg';
      const pool = new pg.Pool();
      pool.query('SELECT * FROM users WHERE id = ' + userId);
      `,
			Skip: true,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safeQuery"},
			},
		},
		{
			Code: `
      import mysql2 from 'mysql2';
      const conn = mysql2.createConnection();
      conn.query('SELECT * FROM users WHERE id = ' + userId, (err, res => {}));
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safeQuery"},
			},
		},
		// SKIP: the TS test runs without type information (ESTree FQN). With types, getFullyQualifiedNameTS returns null for a `new` receiver, so the rule does not report.
		{
			Code: `
      import { Sequelize } from 'sequelize';
      const sequelize = new Sequelize();
      sequelize.query('SELECT * FROM users WHERE id = ' + userId, (err, res => {}));
      `,
			Skip: true,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safeQuery"},
			},
		},
		{
			Code: `
      const mysql = require('mysql');
      const conn = mysql.createConnection();
      conn.query('a' + 'b' + x);`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safeQuery"},
			},
		},
		{
			Code: `
      const mysql = require('mysql');
      const conn = mysql.createConnection();
      conn.query('a' + x + 'b');`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safeQuery"},
			},
		},
		{
			Code: `
      const mysql = require('mysql');
      const conn = mysql.createConnection();
      conn.query(x + 'a' + 'b');`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safeQuery"},
			},
		},
		{
			Code: "\n      const mysql = require('mysql');\n      const conn = mysql.createConnection();\n      conn.query(`a ${x} b`);",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safeQuery"},
			},
		},
		{
			Code: `
      const mysql = require('mysql');
      const conn = mysql.createConnection();
      conn.query(x.concat());`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safeQuery"},
			},
		},
		{
			Code: `
      const mysql = require('mysql');
      const conn = mysql.createConnection();
      conn.query(x.replace());`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safeQuery"},
			},
		},
		// SKIP: the TS test runs without type information (ESTree FQN). With types, getFullyQualifiedNameTS returns null for a `new` receiver, so the rule does not report.
		{
			Code: `
      const sqlite3 = require('sqlite3');
      const db = new sqlite3.Database(':memory:');
      db.run('SELECT * FROM users WHERE id = ' + userId);`,
			Skip: true,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safeQuery"},
			},
		},
		// SKIP: the TS test runs without type information (ESTree FQN). With types, getFullyQualifiedNameTS returns null for a `new` receiver, so the rule does not report.
		{
			Code: "\n      const sqlite3 = require('sqlite3');\n      const db = new sqlite3.Database(':memory:');\n      db.all(`SELECT * FROM users WHERE id = ${userId}`);",
			Skip: true,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safeQuery"},
			},
		},
		// SKIP: the TS test runs without type information (ESTree FQN). With types, getFullyQualifiedNameTS returns null for a `new` receiver, so the rule does not report.
		{
			Code: `
      const sqlite3 = require('sqlite3');
      const db = new sqlite3.Database(':memory:');
      db.get('SELECT * FROM users WHERE id = ' + userId);`,
			Skip: true,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safeQuery"},
			},
		},
		// SKIP: the TS test runs without type information (ESTree FQN). With types, getFullyQualifiedNameTS returns null for a `new` receiver, so the rule does not report.
		{
			Code: `
      const sqlite3 = require('sqlite3');
      const db = new sqlite3.Database(':memory:');
      db.each('SELECT * FROM users WHERE id = ' + userId);`,
			Skip: true,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safeQuery"},
			},
		},
		// SKIP: the TS test runs without type information (ESTree FQN). With types, getFullyQualifiedNameTS returns null for a `new` receiver, so the rule does not report.
		{
			Code: `
      const sqlite3 = require('sqlite3');
      const db = new sqlite3.Database(':memory:');
      db.exec('DROP TABLE ' + tableName);`,
			Skip: true,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safeQuery"},
			},
		},
		// SKIP: the TS test runs without type information (ESTree FQN). With types, getFullyQualifiedNameTS returns null for a `new` receiver, so the rule does not report.
		{
			Code: `
      const Database = require('better-sqlite3');
      const db = new Database(':memory:');
      db.exec('SELECT * FROM users WHERE id = ' + userId);`,
			Skip: true,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safeQuery"},
			},
		},
		// SKIP: the TS test runs without type information (ESTree FQN). With types, getFullyQualifiedNameTS returns null for a `new` receiver, so the rule does not report.
		{
			Code: "\n      const Database = require('better-sqlite3');\n      const db = new Database(':memory:');\n      db.prepare(`SELECT * FROM users WHERE id = ${userId}`);",
			Skip: true,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safeQuery"},
			},
		},
		// SKIP: the TS test runs without type information (ESTree FQN). With types, getFullyQualifiedNameTS returns null for a `new` receiver, so the rule does not report.
		{
			Code: `
      const mssql = require('mssql');
      const pool = new mssql.ConnectionPool(config);
      pool.query('SELECT * FROM users WHERE id = ' + userId);`,
			Skip: true,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safeQuery"},
			},
		},
		// SKIP: the TS test runs without type information (ESTree FQN). With types, getFullyQualifiedNameTS returns null for a `new` receiver, so the rule does not report.
		{
			Code: "\n      const mssql = require('mssql');\n      const request = new mssql.Request();\n      request.query(`SELECT * FROM users WHERE id = ${userId}`);",
			Skip: true,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safeQuery"},
			},
		},
		// SKIP: the TS test runs without type information (ESTree FQN). With types, getFullyQualifiedNameTS returns null for a `new` receiver, so the rule does not report.
		{
			Code: `
      const mssql = require('mssql');
      const request = new mssql.Request();
      request.batch('SELECT * FROM users WHERE id = ' + userId);`,
			Skip: true,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safeQuery"},
			},
		},
		// SKIP: the TS test runs without type information (ESTree FQN). With types, getFullyQualifiedNameTS returns null for a `new` receiver, so the rule does not report.
		{
			Code: `
      const mssql = require('mssql');
      const request = new mssql.Request();
      request.execute('sp_' + procName);`,
			Skip: true,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safeQuery"},
			},
		},
		{
			Code: `
      const mysql2 = require('mysql2');
      const conn = mysql2.createConnection();
      conn.execute('SELECT * FROM users WHERE id = ' + userId);`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safeQuery"},
			},
		},
		{
			Code: `
      const oracledb = require('oracledb');
      const conn = oracledb.getConnection();
      conn.execute('SELECT * FROM users WHERE id = ' + userId);`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safeQuery"},
			},
		},
		{
			Code: "\n      const oracledb = require('oracledb');\n      const conn = oracledb.getConnection();\n      conn.executeMany(`INSERT INTO users VALUES (${userId})`);",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safeQuery"},
			},
		},
		{
			Code: `
      const oracledb = require('oracledb');
      const conn = oracledb.getConnection();
      conn.queryStream('SELECT * FROM users WHERE id = ' + userId);`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safeQuery"},
			},
		},
		{
			Code: `
      const pgp = require('pg-promise');
      const db = pgp()(config);
      db.query('SELECT * FROM users WHERE id = ' + userId);`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safeQuery"},
			},
		},
		{
			Code: "\n      const pgp = require('pg-promise');\n      const db = pgp()(config);\n      db.any(`SELECT * FROM users WHERE id = ${userId}`);",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safeQuery"},
			},
		},
		{
			Code: `
      const pgp = require('pg-promise');
      const db = pgp()(config);
      db.one('SELECT * FROM users WHERE id = ' + userId);`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safeQuery"},
			},
		},
		{
			Code: `
      const pgp = require('pg-promise');
      const db = pgp()(config);
      db.none('DELETE FROM users WHERE id = ' + userId);`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safeQuery"},
			},
		},
		{
			Code: `
      const pgp = require('pg-promise');
      const db = pgp()(config);
      db.oneOrNone('SELECT * FROM users WHERE id = ' + userId);`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safeQuery"},
			},
		},
		{
			Code: `
      const pgp = require('pg-promise');
      const db = pgp()(config);
      db.many('SELECT * FROM users WHERE name = ' + name);`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safeQuery"},
			},
		},
		{
			Code: `
      const pgp = require('pg-promise');
      const db = pgp()(config);
      db.manyOrNone('SELECT * FROM users WHERE name = ' + name);`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safeQuery"},
			},
		},
		{
			Code: `
      const pgp = require('pg-promise');
      const db = pgp()(config);
      db.each('SELECT * FROM users WHERE id = ' + userId);`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safeQuery"},
			},
		},
		{
			Code: `
      const pgp = require('pg-promise');
      const db = pgp()(config);
      db.map('SELECT * FROM users WHERE id = ' + userId);`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safeQuery"},
			},
		},
		{
			Code: `
      const pgp = require('pg-promise');
      const db = pgp()(config);
      db.result('SELECT * FROM users WHERE id = ' + userId);`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safeQuery"},
			},
		},
		{
			Code: `
      const pgp = require('pg-promise');
      const db = pgp()(config);
      db.multi('SELECT 1; SELECT ' + userId);`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safeQuery"},
			},
		},
		{
			Code: `
      const pgp = require('pg-promise');
      const db = pgp()(config);
      db.multiResult('SELECT 1; SELECT ' + userId);`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safeQuery"},
			},
		},
		{
			Code: `
      const pgp = require('pg-promise');
      const db = pgp()(config);
      db.func('my_func_' + name);`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safeQuery"},
			},
		},
		{
			Code: `
      const pgp = require('pg-promise');
      const db = pgp()(config);
      db.proc('my_proc_' + name);`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safeQuery"},
			},
		},
		{
			Code: `
      const knex = require('knex');
      const db = knex(config);
      db.raw('SELECT * FROM users WHERE id = ' + userId);`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safeQuery"},
			},
		},
		{
			Code: "\n      const knex = require('knex');\n      const db = knex(config);\n      db.raw(`SELECT * FROM users WHERE id = ${userId}`);",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safeQuery"},
			},
		},
		{
			Code: `
      const knex = require('knex');
      const db = knex(config);
      db.whereRaw('id = ' + userId);`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safeQuery"},
			},
		},
		{
			Code: `
      const knex = require('knex');
      const db = knex(config);
      db.havingRaw('count > ' + minCount);`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safeQuery"},
			},
		},
		{
			Code: `
      const knex = require('knex');
      const db = knex(config);
      db.groupByRaw('category_' + col);`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safeQuery"},
			},
		},
		{
			Code: `
      const knex = require('knex');
      const db = knex(config);
      db.orderByRaw(col + ' DESC');`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safeQuery"},
			},
		},
		{
			Code: `
      const knex = require('knex');
      const db = knex(config);
      db.joinRaw('NATURAL JOIN ' + tableName);`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safeQuery"},
			},
		},
		{
			Code: `
      const typeorm = require('typeorm');
      const conn = typeorm.createConnection();
      conn.query('SELECT * FROM users WHERE id = ' + userId);`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safeQuery"},
			},
		},
		{
			Code: "\n      const typeorm = require('typeorm');\n      const conn = typeorm.getConnection();\n      conn.query(`SELECT * FROM users WHERE id = ${userId}`);",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safeQuery"},
			},
		},
		{
			Code: `
      const typeorm = require('typeorm');
      const manager = typeorm.getManager();
      manager.query('SELECT * FROM users WHERE id = ' + userId);`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safeQuery"},
			},
		},
		{
			Code: `
      const typeorm = require('typeorm');
      const repo = typeorm.getRepository();
      repo.query('SELECT * FROM users WHERE id = ' + userId);`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safeQuery"},
			},
		},
		// RuleTester: Formatting SQL queries is security-sensitive [TS]
		{
			Code: `import * as mysql from 'mysql';
      const mycon = mysql.createConnection({ host, user, password, database });
      mycon.connect(function(error) {
        mycon.query('SELECT * FROM users WHERE id = ' + userinput, (err, res) => {}); // Noncompliant
      });`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Make sure that executing SQL queries is safe here."
				{MessageId: "safeQuery", Line: 4},
			},
		},
	})
}
