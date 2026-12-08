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
// Go translation of SonarJS rules/S2612/unit.test.ts (master @ 7d097df4).
//
// DIVERGENCES:
//   - The TS test runs the same cases with the JS and the TS parser; Go runs them once.
//   - Cases where the TS gives only an error count have that many MessageId entries
//     (no location); their ranges are checked through the snapshot.
//   - Go-only cases cover legacy and non-decimal numeric literals, parentheses,
//     bitwise operators, optional chains, unknown fs.constants names and the
//     prototype names of a plain object.

package file_permissions

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestFilePermissions(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &FilePermissionsRule, []rule_tester.ValidTestCase{
		{Code: `
    const fs = require('fs');

    // Octal
    fs.chmodSync("/tmp/fs", 0o0770);  // Compliant -rwxrwx---
    fs.chmodSync("/tmp/fs", 0o770);   // Compliant -rwxrwx---
    fs.chmodSync("/tmp/fs", 0o70);    // Compliant ----rwx---
    fs.chmodSync("/tmp/fs", 0o0);     // Compliant ----------

    fs.chmodSync("/tmp/fs", "0770");  // Compliant -rwxrwx---
    fs.chmodSync("/tmp/fs", "770");   // Compliant -rwxrwx---
    fs.chmodSync("/tmp/fs", "70");    // Compliant ----rwx---
    fs.chmodSync("/tmp/fs", "0");     // Compliant ----------
    fs.chmodSync("/tmp/fs", "00770"); // Compliant -rwxrwx---
    fs.chmodSync("/tmp/fs", "00");    // Compliant ----------

    // fs.constants
    fs.chmodSync("/tmp/fs", fs.constants.S_IRUSR); // Compliant -r--------
    fs.chmodSync("/tmp/fs", fs.constants.S_IWUSR); // Compliant --w-------
    fs.chmodSync("/tmp/fs", fs.constants.S_IXUSR); // Compliant ---x------
    fs.chmodSync("/tmp/fs", fs.constants.S_IRWXU); // Compliant -rwx------
    fs.chmodSync("/tmp/fs", fs.constants.S_IRGRP); // Compliant ----r-----
    fs.chmodSync("/tmp/fs", fs.constants.S_IWGRP); // Compliant -----w----
    fs.chmodSync("/tmp/fs", fs.constants.S_IXGRP); // Compliant ------x---
    fs.chmodSync("/tmp/fs", fs.constants.S_IRWXG); // Compliant ----rwx---
    fs.chmodSync("/tmp/fs", fs.constants.S_IRWXU | fs.constants.S_IRWXG); // Compliant -rwxrwx---
    fs.chmodSync("/tmp/fs", fs.constants.S_IRGRP | fs.constants.S_IRUSR); // Compliant -r--r-----

    // Decimal
    // Should raise when the mode as decimal value modulo 8 does not equal zero ($mode%8 !== 0)
    fs.chmodSync("/tmp/fs", 32);     // Compliant; 4 % 8 = 4    ----r-----
    fs.chmodSync("/tmp/fs", 256);   // Compliant; 260 % 8 = 4   -r--------

    // Variable
    let doChmod = (mode) => fs.chmodSync("/tmp/fs", mode); // Compliant; mode value is unknown
  `},
		{Code: `
    process = require('process');

    // Octal
    process.umask(0o777); // Compliant
    process.umask(0o007); // Compliant
    process.umask(0o07); // Compliant
    process.umask(0o7); // Compliant

    // String
    process.umask("0777"); // Compliant
    process.umask("0007"); // Compliant
    process.umask("007"); // Compliant
    process.umask("07"); // Compliant
    process.umask("7"); // Compliant

    // Decimal
    // Should raise when the mask as decimal value modulo 8 does not equal seven ($mode%8 !== 7)
    process.umask(7);   // Compliant 0o007
    process.umask(511); // Compliant 0o777

    // Variable
    let updateUmask = (mode) => process.umask(mode); // Compliant; mode value is unknown
    `},
		{Code: `
    // fs.constants
    fs.chmodSync("/tmp/fs", fs.constants.S_IRUSR); // Compliant -r--------
    fs.chmodSync("/tmp/fs", fs.constants.S_IWUSR); // Compliant --w-------
    fs.chmodSync("/tmp/fs", fs.constants.S_IXUSR); // Compliant ---x------
    fs.chmodSync("/tmp/fs", fs.constants.S_IRWXU); // Compliant -rwx------
    fs.chmodSync("/tmp/fs", fs.constants.S_IRGRP); // Compliant ----r-----
    fs.chmodSync("/tmp/fs", fs.constants.S_IWGRP); // Compliant -----w----
    fs.chmodSync("/tmp/fs", fs.constants.S_IXGRP); // Compliant ------x---
    fs.chmodSync("/tmp/fs", fs.constants.S_IRWXG); // Compliant ----rwx---
    fs.chmodSync("/tmp/fs", fs.constants.S_IRWXU | fs.constants.S_IRWXG); // Compliant -rwxrwx---
    fs.chmodSync("/tmp/fs", fs.constants.S_IRGRP | fs.constants.S_IRUSR); // Compliant -r--r-----
    
    //coverage
    fs.chmodSync("/tmp/fs", fs.constants.S_IRGRP | 0o700); // Compliant -r--r-----
    fs.chmodSync("/tmp/fs", fs.constants.S_IRGRP | foo()); // Compliant -r--r-----    
    fs.chmodSync("/tmp/fs", fs.constants.S_IRGRP & fs.constants.S_IRUSR);
    fs.chmodSync("/tmp/fs", foo());
    fs.chmodSync("/tmp/fs", fs.bla);
    fs.chmodSync("/tmp/fs", /rwx/);
    `},
		{Code: `
      const x = y;
      const y = x;
      fs.chmodSync("/tmp/fs", x);
    `},
		// Go-only.
		{Code: `fs.chmodSync('/tmp/fs', 0770);`},
		{Code: `fs.chmodSync('/tmp/fs', 0x1F8);`},
		{Code: `fs.chmodSync('/tmp/fs', 0O770);`},
		{Code: `fs.chmodSync('/tmp/fs', 0b111000000);`},
		{Code: `fs.chmodSync('/tmp/fs', 0n);`},
		{Code: `fs.chmodSync('/tmp/fs', 0);`},
		{Code: `fs.chmodSync('/tmp/fs', true);`},
		{Code: `fs.chmodSync('/tmp/fs', (0o770));`},
		{Code: `fs.chmodSync('/tmp/fs', fs.constants.S_IRWXU | (fs.constants.S_IRWXG));`},
		{Code: `fs?.chmodSync('/tmp/fs', fs.constants.S_IRUSR);`},
		{Code: `fs.chmodSync('/tmp/fs', fs?.constants.S_IROTH);`},
		{Code: `(fs?.chmodSync)('/tmp/fs', 0o777);`},
		{Code: `fs.chmodSync('/tmp/fs', ...args);`},
		{Code: `fs.chmodSync('/tmp/fs', fs.constants.S_IROTH || 0);`},
		{Code: `import('fs').then(m => m.chmodSync('/tmp/fs', 0o770));`},
		{Code: "fs.chmodSync('/tmp/fs', `777`);"},
		{Code: `process.umask();`},
		{Code: `const process = require('process'); process.umask(0o777 | 0o7);`},
		{Code: `fs.chmodSync('/tmp/fs', 0x4);`},
		{Code: `fs.chmodSync('/tmp/fs', 0b100);`},
	}, []rule_tester.InvalidTestCase{
		{
			Code: `
      const fs = require('fs');
      // Octal
      fs.chmodSync("/tmp/fs", 0o0777);  // Sensitive -rwxrwxrwx`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safePermission", Line: 4, Column: 31, EndLine: 4, EndColumn: 37},
			},
		},
		{
			Code: `
      const fs = require('node:fs');
      // Octal
      fs.chmodSync("/tmp/fs", 0o0777);  // Sensitive -rwxrwxrwx`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safePermission"},
			},
		},
		{
			Code: `
      const fs = require('fs');

      fs.chmod("/tmp/fs", 0o0777);  // Sensitive -rwxrwxrwx
      fs.chmodSync("/tmp/fs", 0o0777);  // Sensitive -rwxrwxrwx
      fs.fchmod("/tmp/fs", 0o0777);  // Sensitive -rwxrwxrwx
      fs.fchmodSync("/tmp/fs", 0o0777);  // Sensitive -rwxrwxrwx
      fs.lchmod("/tmp/fs", 0o0777);  // Sensitive -rwxrwxrwx
      fs.lchmodSync("/tmp/fs", 0o0777);  // Sensitive -rwxrwxrwx`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safePermission"},
				{MessageId: "safePermission"},
				{MessageId: "safePermission"},
				{MessageId: "safePermission"},
				{MessageId: "safePermission"},
				{MessageId: "safePermission"},
			},
		},
		{
			Code: `
      const fsPromises = require('fs').promises;

      fsPromises.chmod("/tmp/fs", 0o0777);  // Sensitive -rwxrwxrwx
      fsPromises.chmodSync("/tmp/fs", 0o0777);  // Sensitive -rwxrwxrwx
      fsPromises.fchmod("/tmp/fs", 0o0777);  // Sensitive -rwxrwxrwx
      fsPromises.fchmodSync("/tmp/fs", 0o0777);  // Sensitive -rwxrwxrwx
      fsPromises.lchmod("/tmp/fs", 0o0777);  // Sensitive -rwxrwxrwx
      fsPromises.lchmodSync("/tmp/fs", 0o0777);  // Sensitive -rwxrwxrwx`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safePermission"},
				{MessageId: "safePermission"},
				{MessageId: "safePermission"},
				{MessageId: "safePermission"},
				{MessageId: "safePermission"},
				{MessageId: "safePermission"},
			},
		},
		{
			Code: `
      const fs = require('fs');

      // Octal
      fs.chmodSync("/tmp/fs", 0o0777);  // Sensitive -rwxrwxrwx
      fs.chmodSync("/tmp/fs", 0o0551);  // Sensitive -r-xr-x--x
      fs.chmodSync("/tmp/fs", 0o0007);  // Sensitive -------rwx
      fs.chmodSync("/tmp/fs", 0o007);   // Sensitive -------rwx
      fs.chmodSync("/tmp/fs", 0o07);    // Sensitive -------rwx
      fs.chmodSync("/tmp/fs", 0o7);     // Sensitive -------rwx
  `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safePermission"},
				{MessageId: "safePermission"},
				{MessageId: "safePermission"},
				{MessageId: "safePermission"},
				{MessageId: "safePermission"},
				{MessageId: "safePermission"},
			},
		},
		{
			Code: `
    const fs = require('fs');

    // String
    fs.chmodSync("/tmp/fs", "777");   // Sensitive -rwxrwxrwx
    fs.chmodSync("/tmp/fs", "551");   // Sensitive -r-xr-x--x
    fs.chmodSync("/tmp/fs", "007");   // Sensitive -------rwx
    fs.chmodSync("/tmp/fs", "07");    // Sensitive -------rwx
    fs.chmodSync("/tmp/fs", "7");     // Sensitive -------rwx
    fs.chmodSync("/tmp/fs", "00777"); // Sensitive -------rwx
    fs.chmodSync("/tmp/fs", "00007"); // Sensitive -------rwx
    fs.chmodSync("/tmp/fs", "0007");  // Sensitive -------rwx
    fs.chmodSync("/tmp/fs", "007");   // Sensitive -------rwx
    fs.chmodSync("/tmp/fs", "07");    // Sensitive -------rwx
    `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safePermission"},
				{MessageId: "safePermission"},
				{MessageId: "safePermission"},
				{MessageId: "safePermission"},
				{MessageId: "safePermission"},
				{MessageId: "safePermission"},
				{MessageId: "safePermission"},
				{MessageId: "safePermission"},
				{MessageId: "safePermission"},
				{MessageId: "safePermission"},
			},
		},
		{
			Code: `
    const fs = require('fs');

    // Decimal
    // Should raise when the mode as decimal value modulo 8 does not equal zero ($mode%8 !== 0)
    fs.chmodSync("/tmp/fs", 4);     // Sensitive; 4 % 8 = 4     -------r--
    fs.chmodSync("/tmp/fs", 260);   // Sensitive; 260 % 8 = 4   -r-----r--
  `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safePermission"},
				{MessageId: "safePermission"},
			},
		},
		{
			Code: `
         // FileHandler
        async function fileHandler() {
          let filehandle;
          try {
            filehandle = fsPromises.open('/tmp/fsPromises', 'r'); // filehandle type is FileHandle (see https://nodejs.org/api/fs.html#fs_class_filehandle)
            // Sensitive function depending on the "mode" parameter
            filehandle.chmod(0o777); // Sensitive
          } finally {
            if (filehandle !== undefined)
              filehandle.close();
          }
        }
     `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safePermission", Line: 8, Column: 30, EndLine: 8, EndColumn: 35},
			},
		},
		{
			Code: `
    var process = require('process');

    // Octal
    process.umask(0o000); // Sensitive
    `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safePermission", Line: 5, Column: 19, EndLine: 5, EndColumn: 24},
			},
		},
		{
			Code: `
    var process = require('process');

    // Octal
    process.umask(0o000); // Sensitive
    process.umask(0o022); // Sensitive
    process.umask(0o22); // Sensitive
    process.umask(0o2); // Sensitive

    // String
    process.umask("0000"); // Sensitive
    process.umask("0022"); // Sensitive
    process.umask("022"); // Sensitive
    process.umask("02"); // Sensitive
    process.umask("0"); // Sensitive
    process.umask("2"); // Sensitive

    // Decimal
    process.umask(0);   // Sensitive 0o000
    process.umask(18);  // Sensitive 0o022
    `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safePermission"},
				{MessageId: "safePermission"},
				{MessageId: "safePermission"},
				{MessageId: "safePermission"},
				{MessageId: "safePermission"},
				{MessageId: "safePermission"},
				{MessageId: "safePermission"},
				{MessageId: "safePermission"},
				{MessageId: "safePermission"},
				{MessageId: "safePermission"},
				{MessageId: "safePermission"},
				{MessageId: "safePermission"},
			},
		},
		{
			Code: `
      // fs.constants
      fs.chmodSync("/tmp/fs", fs.constants.S_IROTH); // Sensitive -------r--
      fs.chmodSync("/tmp/fs", fs.constants.S_IWOTH); // Sensitive --------w-
      fs.chmodSync("/tmp/fs", fs.constants.S_IXOTH); // Sensitive ---------x
      fs.chmodSync("/tmp/fs", fs.constants.S_IRWXO); // Sensitive -------rwx
      fs.chmodSync("/tmp/fs", fs.constants.S_IRWXU | fs.constants.S_IRWXG | fs.constants.S_IRWXO); // Sensitive -rwxrwxrwx
      fs.chmodSync("/tmp/fs", fs.constants.S_IROTH | fs.constants.S_IRGRP | fs.constants.S_IRUSR); // Sensitive -r--r--r--
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safePermission"},
				{MessageId: "safePermission"},
				{MessageId: "safePermission"},
				{MessageId: "safePermission"},
				{MessageId: "safePermission"},
				{MessageId: "safePermission"},
			},
		},
		{
			Code: `
      const mode = fs.constants.S_IROTH;
      fs.chmodSync("/tmp/fs", mode); // Sensitive -------r--
      fs.chmodSync("/tmp/fs", fs.constants.S_IRWXU | mode); // Sensitive -------r--
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safePermission"},
				{MessageId: "safePermission"},
			},
		},
		// Go-only.
		{
			Code: `fs.chmodSync('/tmp/fs', 0777);`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safePermission", Line: 1, Column: 25, EndLine: 1, EndColumn: 29},
			},
		},
		{
			Code: `fs.chmodSync('/tmp/fs', (0o777));`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safePermission", Line: 1, Column: 26, EndLine: 1, EndColumn: 31},
			},
		},
		{
			Code: `fs.chmodSync('/tmp/fs', 0o770 | 0o007);`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safePermission", Line: 1, Column: 25, EndLine: 1, EndColumn: 38},
			},
		},
		{
			Code: `fs.chmodSync('/tmp/fs', 4.0);`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safePermission", Line: 1, Column: 25, EndLine: 1, EndColumn: 28},
			},
		},
		{
			Code: `fs.chmodSync('/tmp/fs', 1_0);`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safePermission", Line: 1, Column: 25, EndLine: 1, EndColumn: 28},
			},
		},
		{
			Code: `fs.chmodSync('/tmp/fs', ' 07');`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safePermission", Line: 1, Column: 25, EndLine: 1, EndColumn: 30},
			},
		},
		{
			Code: `fs.chmodSync('/tmp/fs', 'x');
fs.chmodSync('/tmp/fs', '-1');`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safePermission", Line: 2, Column: 25, EndLine: 2, EndColumn: 29},
			},
		},
		{
			Code: `fs?.chmodSync('/tmp/fs', 0o777);`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safePermission", Line: 1, Column: 26, EndLine: 1, EndColumn: 31},
			},
		},
		{
			Code: `fs.chmodSync('/tmp/fs', fs.constants['S_IROTH']);
fs.chmodSync('/tmp/fs', fs.constants.NOPE);`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safePermission", Line: 2, Column: 25, EndLine: 2, EndColumn: 42},
			},
		},
		{
			Code: `fs.chmodSync('/tmp/fs', fs.constants.toString);
fs.chmodSync('/tmp/fs', fs.constants.toString | fs.constants.S_IRUSR);`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safePermission", Line: 1, Column: 25, EndLine: 1, EndColumn: 46},
			},
		},
		{
			Code: `fs['chmodSync']('/tmp/fs', 0o777);
fs[chmodSync]('/tmp/fs', 0o777);`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safePermission", Line: 2, Column: 26, EndLine: 2, EndColumn: 31},
			},
		},
		{
			Code: `fs.chmodSync('/tmp/fs', fs.constants.S_IROTH | 0xFFFFFFFF00);
fs.chmodSync(0o7);`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safePermission", Line: 2, Column: 14, EndLine: 2, EndColumn: 17},
			},
		},
	})
}
