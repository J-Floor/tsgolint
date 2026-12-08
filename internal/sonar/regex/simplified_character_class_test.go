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
// Go-only tests for simplified_character_class.go. There is no SonarJS unit test
// of simplified-regex-character-class.ts (it is exercised through S5869's
// unit.test.ts); these tests check the sorted-slice replacement of
// functional-red-black-tree against the real package.
//
// DIVERGENCES: none (Go-only tests).

package regex

import (
	"encoding/json"
	"fmt"
	"reflect"
	"testing"
)

// simplifiedCharacterClassOracle holds the output of the TS algorithm of
// simplified-regex-character-class.ts (addRange, findIntersections) run with the
// real functional-red-black-tree 1.0.1 under Node, for pseudo-random range
// sequences produced by the xorshift32 generator below (seed 2463534242). Each
// case builds two classes a and b from `ops` (element ids a0.., b0..), then dumps
// their entries and the intersections b.findIntersections(a) (inter) and
// a.findIntersections(b) (inter2). The generator script:
//
//	// Differential oracle: the algorithm of simplified-regex-character-class.ts (class body
//	// only, flags irrelevant) over the real functional-red-black-tree 1.0.1.
//	const createTree = require('/home/stan/Repos/Perso/adhd-stats-data/node_modules/functional-red-black-tree');
//	const MAX_CODE_POINT = 0x10ffff;
//	class S {
//	  contents = createTree();
//	  findIntersections(that) {
//	    const iter = that.contents.begin;
//	    const intersections = [];
//	    if (iter.key === undefined) return intersections;
//	    while (iter.hasNext) {
//	      const { key, value } = iter;
//	      iter.next();
//	      const to = iter.value ? iter.key : iter.key - 1;
//	      if (value && this.hasEntryBetween(key, to)) intersections.push(value);
//	    }
//	    if (iter.value && this.hasEntryBetween(iter.key, MAX_CODE_POINT)) intersections.push(iter.value);
//	    return intersections;
//	  }
//	  hasEntryBetween(from, to) {
//	    const before = this.contents.le(from);
//	    return (before.key !== undefined && before.value) || !this.isRangeEmpty(from + 1, to + 1);
//	  }
//	  isRangeEmpty(from, to) {
//	    let isEmpty = true;
//	    this.contents.forEach(() => (isEmpty = false), from, to);
//	    return isEmpty;
//	  }
//	  addRange(from, to, element) {
//	    const oldEntry = this.contents.le(to);
//	    const oldEnd = oldEntry.key === undefined ? undefined : this.contents.gt(oldEntry.key).key;
//	    this.contents = this.put(from, element, this.contents);
//	    const iterator = this.contents.begin;
//	    while (iterator.key !== undefined) {
//	      if (iterator.key > from && iterator.key <= to && iterator.value === undefined) {
//	        this.contents = iterator.update(element);
//	      }
//	      iterator.next();
//	    }
//	    const next = to + 1;
//	    if (next <= MAX_CODE_POINT) {
//	      if (oldEntry.key !== undefined && oldEntry.value && (oldEnd === undefined || oldEnd > next)) {
//	        this.contents = this.put(next, oldEntry.value, this.contents);
//	      } else if (this.contents.find(next).key === undefined) {
//	        this.contents = this.put(next, undefined, this.contents);
//	      }
//	    }
//	  }
//	  put(key, value, tree) {
//	    const entry = tree.find(key);
//	    if (entry.valid) return entry.update(value);
//	    return tree.insert(key, value);
//	  }
//	  dump() {
//	    const out = [];
//	    const it = this.contents.begin;
//	    while (it.key !== undefined) { out.push([it.key, it.value ? it.value.id : null]); it.next(); }
//	    return out;
//	  }
//	}
//	let x = 2463534242;
//	function rnd(n) { x ^= x << 13; x >>>= 0; x ^= x >>> 17; x ^= x << 5; x >>>= 0; return x % n; }
//	const cases = [];
//	for (let c = 0; c < 80; c++) {
//	  const mk = (prefix) => {
//	    const s = new S(); const ops = [];
//	    const n = 1 + rnd(7);
//	    for (let i = 0; i < n; i++) {
//	      const from = rnd(30); let to = from + rnd(12);
//	      if (rnd(10) === 0) to = MAX_CODE_POINT;
//	      if (rnd(12) === 0) { /* a range starting at 0 */ }
//	      s.addRange(from, to, { id: prefix + i });
//	      ops.push([from, to]);
//	    }
//	    return { s, ops };
//	  };
//	  const a = mk('a'), b = mk('b');
//	  cases.push({ a: a.ops, b: b.ops, dumpA: a.s.dump(), dumpB: b.s.dump(), inter: b.s.findIntersections(a.s).map(v => v.id), inter2: a.s.findIntersections(b.s).map(v => v.id) });
//	}
//	require('fs').writeFileSync('cases.json', JSON.stringify(cases));
//	console.log(cases.length, JSON.stringify(cases).length);
//	// count cases where the "only last update" quirk matters
//	let q = 0;
const simplifiedCharacterClassOracle = `[{"a":[[16,24],[2,12]],"b":[[11,20],[16,24],[28,35],[21,25],[17,17]],"dumpA":[[2,"a1"],[13,null],[16,"a0"],[25,null]],"dumpB":[[11,"b0"],[16,"b1"],[17,"b4"],[18,"b1"],[21,"b3"],[25,"b3"],[26,null],[28,"b2"],[36,null]],"inter":["a1","a0"],"inter2":["b0","b1","b4","b1","b3"]},{"a":[[29,38],[24,1114111]],"b":[[16,25],[2,5],[27,28],[3,9],[7,16],[1,9],[7,18]],"dumpA":[[24,"a1"],[29,"a0"],[39,"a1"]],"dumpB":[[1,"b5"],[2,"b1"],[3,"b3"],[6,"b3"],[7,"b6"],[10,"b4"],[16,"b0"],[17,"b0"],[19,"b0"],[26,null],[27,"b2"],[29,null]],"inter":["a1"],"inter2":["b0","b2"]},{"a":[[8,16],[16,19],[18,21],[27,36],[0,1114111],[24,28],[26,34]],"b":[[9,10],[14,25]],"dumpA":[[0,"a4"],[8,"a0"],[16,"a1"],[17,"a1"],[18,"a2"],[20,"a2"],[22,null],[24,"a5"],[26,"a6"],[27,"a3"],[29,"a3"],[35,"a3"],[37,"a4"]],"dumpB":[[9,"b0"],[11,null],[14,"b1"],[26,null]],"inter":["a0","a1","a1","a2","a2","a5"],"inter2":["b0","b1"]},{"a":[[7,1114111],[25,25],[20,24]],"b":[[1,1114111],[13,13]],"dumpA":[[7,"a0"],[20,"a2"],[25,"a1"],[26,"a0"]],"dumpB":[[1,"b0"],[13,"b1"],[14,"b0"]],"inter":["a0","a2","a1","a0"],"inter2":["b0","b1","b0"]},{"a":[[10,17],[29,35],[11,17],[17,21],[26,35]],"b":[[26,1114111],[12,1114111],[20,29],[4,4],[10,14],[24,34],[25,36]],"dumpA":[[10,"a0"],[11,"a2"],[17,"a3"],[18,"a3"],[22,null],[26,"a4"],[29,"a1"],[36,null]],"dumpB":[[4,"b3"],[5,null],[10,"b4"],[12,"b1"],[15,"b1"],[20,"b2"],[24,"b5"],[25,"b6"],[26,"b0"],[30,"b0"],[35,"b0"],[37,"b0"]],"inter":["a0","a2","a3","a3","a4","a1"],"inter2":["b4","b1","b1","b2","b6","b0","b0","b0"]},{"a":[[7,18],[13,21],[3,5],[10,18]],"b":[[5,1114111]],"dumpA":[[3,"a2"],[6,null],[7,"a0"],[10,"a3"],[13,"a1"],[19,"a1"],[22,null]],"dumpB":[[5,"b0"]],"inter":["a2","a0","a3","a1","a1"],"inter2":["b0"]},{"a":[[22,30],[11,1114111],[5,7],[3,12],[9,16]],"b":[[12,14],[11,1114111],[9,12],[13,13]],"dumpA":[[3,"a3"],[5,"a2"],[8,"a3"],[9,"a4"],[11,"a1"],[13,"a1"],[17,"a1"],[22,"a0"],[31,"a1"]],"dumpB":[[9,"b2"],[11,"b1"],[12,"b0"],[13,"b3"],[14,"b0"],[15,"b1"]],"inter":["a3","a4","a1","a1","a1","a0","a1"],"inter2":["b2","b1","b0","b3","b0","b1"]},{"a":[[11,11],[13,22],[24,29],[12,17]],"b":[[28,29],[12,1114111]],"dumpA":[[11,"a0"],[12,"a3"],[13,"a1"],[18,"a1"],[23,null],[24,"a2"],[30,null]],"dumpB":[[12,"b1"],[28,"b0"],[30,"b1"]],"inter":["a0","a3","a1","a1","a2"],"inter2":["b1","b0"]},{"a":[[7,7]],"b":[[24,27],[8,8],[1,7],[14,14]],"dumpA":[[7,"a0"],[8,null]],"dumpB":[[1,"b2"],[8,"b1"],[9,null],[14,"b3"],[15,null],[24,"b0"],[28,null]],"inter":["a0"],"inter2":["b2"]},{"a":[[26,28],[16,23]],"b":[[28,30]],"dumpA":[[16,"a1"],[24,null],[26,"a0"],[29,null]],"dumpB":[[28,"b0"],[31,null]],"inter":["a0"],"inter2":["b0"]},{"a":[[22,23],[22,27],[15,20]],"b":[[27,31],[23,26],[5,15],[15,26]],"dumpA":[[15,"a2"],[21,null],[22,"a1"],[24,"a1"],[28,null]],"dumpB":[[5,"b2"],[15,"b3"],[16,"b3"],[23,"b1"],[27,"b0"],[32,null]],"inter":["a2","a1","a1"],"inter2":["b2","b3","b3","b1","b0"]},{"a":[[26,1114111],[19,21],[17,22]],"b":[[9,16],[1,3],[4,6],[3,10]],"dumpA":[[17,"a2"],[19,"a1"],[22,"a2"],[23,null],[26,"a0"]],"dumpB":[[1,"b1"],[3,"b3"],[4,"b2"],[7,"b3"],[9,"b0"],[11,"b0"],[17,null]],"inter":[],"inter2":[]},{"a":[[25,35],[26,27],[26,35],[21,32],[17,1114111],[8,10],[3,8]],"b":[[9,20],[18,20]],"dumpA":[[3,"a6"],[8,"a5"],[9,"a5"],[11,null],[17,"a4"],[21,"a3"],[25,"a0"],[26,"a2"],[28,"a0"],[33,"a0"],[36,"a4"]],"dumpB":[[9,"b0"],[18,"b1"],[21,null]],"inter":["a5","a5","a4"],"inter2":["b0","b1"]},{"a":[[24,31],[18,20],[19,1114111],[13,18]],"b":[[10,14],[27,28]],"dumpA":[[13,"a3"],[18,"a1"],[19,"a2"],[21,null],[24,"a0"],[32,"a2"]],"dumpB":[[10,"b0"],[15,null],[27,"b1"],[29,null]],"inter":["a3","a0"],"inter2":["b0","b1"]},{"a":[[1,5],[16,1114111],[26,29],[20,30],[9,17],[12,13],[27,36]],"b":[[17,26],[24,35],[2,12],[18,28],[17,26],[19,27],[22,33]],"dumpA":[[1,"a0"],[6,null],[9,"a4"],[12,"a5"],[14,"a4"],[16,"a1"],[18,"a1"],[20,"a3"],[26,"a2"],[27,"a6"],[30,"a1"],[31,"a1"],[37,"a1"]],"dumpB":[[2,"b2"],[13,null],[17,"b4"],[18,"b3"],[19,"b5"],[22,"b6"],[24,"b1"],[27,"b1"],[28,"b1"],[29,"b1"],[34,"b1"],[36,null]],"inter":["a0","a4","a5","a1","a1","a3","a2","a6","a1","a1"],"inter2":["b2","b4","b3","b5","b6","b1","b1","b1","b1","b1"]},{"a":[[15,16],[3,6],[14,15],[1,3],[9,19],[17,26],[12,14]],"b":[[0,6]],"dumpA":[[1,"a3"],[3,"a1"],[4,"a1"],[7,null],[9,"a4"],[12,"a6"],[14,"a2"],[15,"a0"],[16,"a0"],[17,"a5"],[20,"a5"],[27,null]],"dumpB":[[0,"b0"],[7,null]],"inter":["a3","a1","a1"],"inter2":["b0"]},{"a":[[21,21],[20,22],[0,6],[4,15],[13,20],[4,9]],"b":[[11,12],[5,14],[21,25],[17,19],[16,24],[23,26],[9,16]],"dumpA":[[0,"a2"],[4,"a5"],[7,"a3"],[10,"a3"],[13,"a4"],[16,"a4"],[20,"a1"],[21,"a0"],[22,"a1"],[23,null]],"dumpB":[[5,"b1"],[9,"b6"],[11,"b0"],[13,"b1"],[15,"b6"],[16,"b4"],[17,"b3"],[20,"b4"],[21,"b2"],[23,"b5"],[25,"b2"],[26,"b5"],[27,null]],"inter":["a5","a3","a3","a4","a4","a1","a0","a1"],"inter2":["b1","b6","b0","b1","b6","b4","b3","b4","b2"]},{"a":[[6,9],[24,24],[4,10],[23,34]],"b":[[0,1114111],[23,29],[24,32],[26,28]],"dumpA":[[4,"a2"],[6,"a0"],[10,"a2"],[11,null],[23,"a3"],[24,"a1"],[25,"a3"],[35,null]],"dumpB":[[0,"b0"],[23,"b1"],[24,"b2"],[26,"b3"],[29,"b2"],[30,"b0"],[33,"b0"]],"inter":["a2","a0","a2","a3","a1","a3"],"inter2":["b0","b1","b2","b3","b2","b0","b0"]},{"a":[[22,29],[7,15],[29,38],[15,1114111],[23,29]],"b":[[27,27],[16,26],[13,19],[15,1114111]],"dumpA":[[7,"a1"],[15,"a3"],[16,null],[22,"a0"],[23,"a4"],[29,"a2"],[30,"a2"],[39,"a3"]],"dumpB":[[13,"b2"],[15,"b3"],[16,"b1"],[20,"b1"],[27,"b0"],[28,"b3"]],"inter":["a1","a3","a0","a4","a2","a2","a3"],"inter2":["b2","b3","b1","b0","b3"]},{"a":[[21,22],[21,24],[0,1114111],[25,26],[5,15]],"b":[[28,30],[17,25],[19,24],[24,30],[18,1114111],[14,14]],"dumpA":[[0,"a2"],[5,"a4"],[16,"a2"],[21,"a1"],[23,"a1"],[25,"a3"],[27,"a2"]],"dumpB":[[14,"b5"],[15,null],[17,"b1"],[18,"b4"],[19,"b2"],[24,"b3"],[25,"b1"],[26,"b3"],[28,"b0"],[31,"b4"]],"inter":["a4","a2","a1","a1","a3","a2"],"inter2":["b5","b1","b4","b2","b3","b1","b3","b0","b4"]},{"a":[[15,17],[23,32],[25,27],[23,30],[5,16]],"b":[[0,4],[26,31],[13,24],[7,9],[27,33]],"dumpA":[[5,"a4"],[15,"a0"],[17,"a0"],[18,null],[23,"a3"],[25,"a2"],[28,"a1"],[31,"a1"],[33,null]],"dumpB":[[0,"b0"],[5,null],[7,"b3"],[10,null],[13,"b2"],[25,null],[26,"b1"],[27,"b4"],[32,"b4"],[34,null]],"inter":["a4","a0","a0","a3","a2","a1","a1"],"inter2":["b3","b2","b1","b4","b4"]},{"a":[[8,18],[16,27],[9,14],[28,33],[27,32]],"b":[[8,19],[6,16],[24,30],[6,15],[14,14],[29,31],[1,1114111]],"dumpA":[[8,"a0"],[9,"a2"],[15,"a0"],[16,"a1"],[19,"a1"],[27,"a4"],[28,"a3"],[33,"a3"],[34,null]],"dumpB":[[1,"b6"],[6,"b3"],[8,"b0"],[14,"b4"],[15,"b0"],[16,"b0"],[17,"b0"],[20,null],[24,"b2"],[29,"b5"],[31,"b5"],[32,"b6"]],"inter":["a0","a2","a0","a1","a1","a4","a3","a3"],"inter2":["b3","b0","b4","b0","b0","b0","b2","b5","b5","b6"]},{"a":[[7,18],[7,16],[7,18],[15,24],[20,26],[9,13]],"b":[[20,30]],"dumpA":[[7,"a2"],[9,"a5"],[14,"a2"],[15,"a3"],[17,"a0"],[19,"a3"],[20,"a4"],[25,"a4"],[27,null]],"dumpB":[[20,"b0"],[31,null]],"inter":["a3","a4","a4"],"inter2":["b0"]},{"a":[[3,1114111],[0,0],[12,20],[15,24],[19,21]],"b":[[28,30],[17,19],[9,14]],"dumpA":[[0,"a1"],[1,null],[3,"a0"],[12,"a2"],[15,"a3"],[19,"a4"],[21,"a0"],[22,"a0"],[25,"a0"]],"dumpB":[[9,"b2"],[15,null],[17,"b1"],[20,null],[28,"b0"],[31,null]],"inter":["a0","a2","a3","a4","a0"],"inter2":["b2","b1","b0"]},{"a":[[20,26],[6,1114111],[10,13],[18,24],[22,25],[17,26],[6,6]],"b":[[25,30]],"dumpA":[[6,"a6"],[7,"a1"],[10,"a2"],[14,"a1"],[17,"a5"],[18,"a3"],[20,"a0"],[22,"a4"],[25,"a0"],[26,"a0"],[27,"a1"]],"dumpB":[[25,"b0"],[31,null]],"inter":["a4","a0","a0","a1"],"inter2":["b0"]},{"a":[[28,32],[15,26],[4,5]],"b":[[18,26],[25,34],[16,19],[5,16],[5,12],[20,31],[9,13]],"dumpA":[[4,"a2"],[6,null],[15,"a1"],[27,null],[28,"a0"],[33,null]],"dumpB":[[5,"b4"],[9,"b6"],[13,"b3"],[14,"b3"],[16,"b2"],[17,"b2"],[18,"b0"],[20,"b5"],[25,"b1"],[27,"b1"],[32,"b1"],[35,null]],"inter":["a2","a1","a0"],"inter2":["b4","b3","b2","b2","b0","b5","b1","b1","b1"]},{"a":[[14,14],[14,14],[14,15],[29,36],[2,11]],"b":[[18,18],[11,17],[20,1114111]],"dumpA":[[2,"a4"],[12,null],[14,"a2"],[15,"a2"],[16,null],[29,"a3"],[37,null]],"dumpB":[[11,"b1"],[18,"b0"],[19,null],[20,"b2"]],"inter":["a4","a2","a2","a3"],"inter2":["b1","b2"]},{"a":[[2,8]],"b":[[21,22],[5,8],[5,12],[15,24]],"dumpA":[[2,"a0"],[9,null]],"dumpB":[[5,"b2"],[9,"b2"],[13,null],[15,"b3"],[21,"b0"],[23,"b3"],[25,null]],"inter":["a0"],"inter2":["b2"]},{"a":[[10,10],[3,11]],"b":[[29,33],[4,5],[10,19],[1,5]],"dumpA":[[3,"a1"],[10,"a0"],[11,"a1"],[12,null]],"dumpB":[[1,"b3"],[4,"b1"],[6,null],[10,"b2"],[20,null],[29,"b0"],[34,null]],"inter":["a1","a0","a1"],"inter2":["b3","b1","b2"]},{"a":[[27,36],[11,15],[9,20]],"b":[[14,19],[0,1],[11,14],[25,29],[9,10],[8,1114111],[0,3]],"dumpA":[[9,"a2"],[11,"a1"],[16,"a2"],[21,null],[27,"a0"],[37,null]],"dumpB":[[0,"b6"],[2,"b6"],[4,null],[8,"b5"],[9,"b4"],[11,"b2"],[14,"b0"],[15,"b0"],[20,null],[25,"b3"],[30,"b5"]],"inter":["a2","a1","a2","a0"],"inter2":["b5","b4","b2","b0","b0","b3","b5"]},{"a":[[15,25],[12,18],[12,15],[11,16],[29,31],[13,19]],"b":[[21,32],[24,34],[10,13]],"dumpA":[[11,"a3"],[12,"a2"],[13,"a5"],[15,"a0"],[16,"a0"],[17,"a0"],[19,"a0"],[20,"a0"],[26,null],[29,"a4"],[32,null]],"dumpB":[[10,"b2"],[14,null],[21,"b0"],[24,"b1"],[33,"b1"],[35,null]],"inter":["a3","a2","a5","a0","a4"],"inter2":["b2","b0","b1"]},{"a":[[15,24]],"b":[[20,20]],"dumpA":[[15,"a0"],[25,null]],"dumpB":[[20,"b0"],[21,null]],"inter":["a0"],"inter2":["b0"]},{"a":[[0,0],[28,31],[20,20],[19,1114111],[20,30]],"b":[[8,1114111],[4,15],[25,36],[0,1114111],[11,12],[6,17]],"dumpA":[[0,"a0"],[1,null],[19,"a3"],[20,"a4"],[21,"a4"],[28,"a1"],[31,"a1"],[32,"a3"]],"dumpB":[[0,"b3"],[4,"b1"],[6,"b5"],[8,"b0"],[11,"b4"],[13,"b0"],[16,"b0"],[18,"b0"],[25,"b2"],[37,"b0"]],"inter":["a0","a3","a4","a4","a1","a1","a3"],"inter2":["b3","b0","b2","b0"]},{"a":[[26,28],[19,1114111],[2,4]],"b":[[13,22],[20,31],[15,25]],"dumpA":[[2,"a2"],[5,null],[19,"a1"],[26,"a0"],[29,"a1"]],"dumpB":[[13,"b0"],[15,"b2"],[20,"b1"],[23,"b1"],[26,"b1"],[32,null]],"inter":["a1","a0","a1"],"inter2":["b2","b1","b1","b1"]},{"a":[[15,26],[29,30],[24,1114111],[5,11],[25,25],[17,26]],"b":[[17,26]],"dumpA":[[5,"a3"],[12,null],[15,"a0"],[17,"a5"],[24,"a2"],[25,"a4"],[26,"a2"],[27,null],[29,"a1"],[31,"a2"]],"dumpB":[[17,"b0"],[27,null]],"inter":["a0","a5","a2","a4","a2"],"inter2":["b0"]},{"a":[[22,23],[17,19],[14,18]],"b":[[9,19],[28,28],[18,20],[24,34]],"dumpA":[[14,"a2"],[17,"a1"],[19,"a1"],[20,null],[22,"a0"],[24,null]],"dumpB":[[9,"b0"],[18,"b2"],[20,"b2"],[21,null],[24,"b3"],[28,"b1"],[29,"b3"],[35,null]],"inter":["a2","a1","a1"],"inter2":["b0","b2"]},{"a":[[15,1114111],[23,34],[15,19]],"b":[[4,7],[2,12],[22,26],[3,1114111],[7,18],[18,29]],"dumpA":[[15,"a2"],[20,"a0"],[23,"a1"],[35,"a0"]],"dumpB":[[2,"b1"],[3,"b3"],[4,"b0"],[7,"b4"],[8,"b1"],[13,"b4"],[18,"b5"],[19,"b5"],[22,"b2"],[27,"b3"],[30,"b3"]],"inter":["a2","a0","a1","a0"],"inter2":["b4","b5","b5","b2","b3","b3"]},{"a":[[3,11],[25,30],[9,14],[28,38]],"b":[[14,19],[28,33]],"dumpA":[[3,"a0"],[9,"a2"],[12,"a2"],[15,null],[25,"a1"],[28,"a3"],[31,"a3"],[39,null]],"dumpB":[[14,"b0"],[20,null],[28,"b1"],[34,null]],"inter":["a2","a1","a3","a3"],"inter2":["b0","b1"]},{"a":[[19,22],[0,6],[4,7],[18,23],[0,6],[12,22]],"b":[[6,14],[4,15],[14,22]],"dumpA":[[0,"a4"],[4,"a2"],[7,"a2"],[8,null],[12,"a5"],[18,"a3"],[19,"a0"],[23,"a3"],[24,null]],"dumpB":[[4,"b1"],[6,"b0"],[14,"b2"],[15,"b1"],[16,"b2"],[23,null]],"inter":["a4","a2","a2","a5","a3","a0"],"inter2":["b1","b0","b2","b1","b2"]},{"a":[[2,11],[15,25],[5,13],[6,17],[7,13],[13,18]],"b":[[16,17],[21,26],[8,17],[20,29],[5,13]],"dumpA":[[2,"a0"],[5,"a2"],[6,"a3"],[7,"a4"],[12,"a2"],[13,"a5"],[14,"a3"],[15,"a1"],[18,"a1"],[19,"a1"],[26,null]],"dumpB":[[5,"b4"],[8,"b2"],[14,"b2"],[16,"b0"],[18,null],[20,"b3"],[21,"b1"],[27,"b3"],[30,null]],"inter":["a0","a2","a3","a4","a2","a5","a3","a1","a1"],"inter2":["b4","b2","b2","b0","b3","b1"]},{"a":[[10,12],[13,1114111],[1,9],[8,8],[25,35]],"b":[[15,22],[25,31],[0,3]],"dumpA":[[1,"a2"],[8,"a3"],[9,"a2"],[10,"a0"],[13,"a1"],[25,"a4"],[36,"a1"]],"dumpB":[[0,"b2"],[4,null],[15,"b0"],[23,null],[25,"b1"],[32,null]],"inter":["a2","a1","a4"],"inter2":["b2","b0","b1"]},{"a":[[18,24],[0,2],[10,10],[24,27],[16,1114111]],"b":[[16,19],[22,32],[3,7],[27,38],[27,33],[7,16],[29,1114111]],"dumpA":[[0,"a1"],[3,null],[10,"a2"],[11,null],[16,"a4"],[18,"a0"],[24,"a3"],[25,"a3"],[28,"a4"]],"dumpB":[[3,"b2"],[7,"b5"],[8,"b5"],[16,"b0"],[17,"b0"],[20,null],[22,"b1"],[27,"b4"],[29,"b6"],[33,"b3"],[34,"b3"],[39,"b6"]],"inter":["a2","a4","a0","a3","a3","a4"],"inter2":["b5","b0","b0","b1","b4","b6","b3","b3","b6"]},{"a":[[6,8],[9,12],[9,1114111],[3,8],[2,6],[10,11]],"b":[[7,17],[8,17],[11,14],[22,24],[17,23],[11,19],[23,29]],"dumpA":[[2,"a4"],[3,"a3"],[6,"a0"],[7,"a0"],[9,"a2"],[10,"a5"],[12,"a2"],[13,"a2"]],"dumpB":[[7,"b0"],[8,"b1"],[11,"b5"],[15,"b1"],[17,"b4"],[18,"b4"],[20,"b4"],[22,"b3"],[23,"b6"],[24,"b3"],[25,"b6"],[30,null]],"inter":["a0","a0","a2","a5","a2","a2"],"inter2":["b0","b1","b5","b1","b4","b4","b4","b3","b6","b3","b6"]},{"a":[[14,1114111],[21,23],[25,34]],"b":[[19,21],[19,21],[18,18],[11,17],[19,22],[4,15]],"dumpA":[[14,"a0"],[21,"a1"],[24,"a0"],[25,"a2"],[35,"a0"]],"dumpB":[[4,"b5"],[11,"b3"],[16,"b3"],[18,"b2"],[19,"b4"],[22,"b4"],[23,null]],"inter":["a0","a1"],"inter2":["b3","b3","b2","b4","b4"]},{"a":[[27,38]],"b":[[28,32],[5,15]],"dumpA":[[27,"a0"],[39,null]],"dumpB":[[5,"b1"],[16,null],[28,"b0"],[33,null]],"inter":["a0"],"inter2":["b0"]},{"a":[[7,17],[15,1114111],[17,24],[3,14]],"b":[[23,32],[20,28],[15,20],[13,1114111],[24,29]],"dumpA":[[3,"a3"],[7,"a0"],[15,"a1"],[17,"a2"],[18,"a1"],[25,"a1"]],"dumpB":[[13,"b3"],[15,"b2"],[20,"b1"],[21,"b1"],[23,"b0"],[24,"b4"],[29,"b0"],[30,"b0"],[33,"b3"]],"inter":["a0","a1","a2","a1","a1"],"inter2":["b3","b2","b1","b1","b0","b4","b0","b0","b3"]},{"a":[[2,3],[29,36],[9,16]],"b":[[1,11],[12,17],[7,14],[12,16]],"dumpA":[[2,"a0"],[4,null],[9,"a2"],[17,null],[29,"a1"],[37,null]],"dumpB":[[1,"b0"],[7,"b2"],[12,"b3"],[15,"b1"],[17,"b1"],[18,null]],"inter":["a0","a2"],"inter2":["b0","b2","b3","b1"]},{"a":[[10,10],[10,14],[7,10],[28,32]],"b":[[12,1114111],[17,23]],"dumpA":[[7,"a2"],[10,"a1"],[11,"a1"],[15,null],[28,"a3"],[33,null]],"dumpB":[[12,"b0"],[17,"b1"],[24,"b0"]],"inter":["a1","a3"],"inter2":["b0","b0"]},{"a":[[25,27],[15,19],[21,23],[17,21],[26,30]],"b":[[8,19],[3,12]],"dumpA":[[15,"a1"],[17,"a3"],[20,"a3"],[21,"a2"],[22,"a2"],[24,null],[25,"a0"],[26,"a4"],[28,"a4"],[31,null]],"dumpB":[[3,"b1"],[8,"b0"],[13,"b0"],[20,null]],"inter":["a1","a3"],"inter2":["b0"]},{"a":[[28,34]],"b":[[7,10],[21,24]],"dumpA":[[28,"a0"],[35,null]],"dumpB":[[7,"b0"],[11,null],[21,"b1"],[25,null]],"inter":[],"inter2":[]},{"a":[[21,27],[15,18],[16,19]],"b":[[22,26],[4,5],[2,1114111]],"dumpA":[[15,"a1"],[16,"a2"],[19,"a2"],[20,null],[21,"a0"],[28,null]],"dumpB":[[2,"b2"],[4,"b1"],[6,null],[22,"b0"],[27,"b2"]],"inter":["a0"],"inter2":["b0","b2"]},{"a":[[1,5],[0,6],[14,19]],"b":[[15,15],[28,37]],"dumpA":[[0,"a1"],[1,"a0"],[6,"a1"],[7,null],[14,"a2"],[20,null]],"dumpB":[[15,"b0"],[16,null],[28,"b1"],[38,null]],"inter":["a2"],"inter2":["b0"]},{"a":[[11,14],[7,17],[9,15],[15,1114111],[4,13],[8,10],[19,30]],"b":[[12,14],[22,32],[17,28],[12,1114111],[15,25]],"dumpA":[[4,"a4"],[7,"a1"],[8,"a5"],[9,"a2"],[11,"a0"],[14,"a0"],[15,"a3"],[16,"a1"],[18,"a3"],[19,"a6"],[31,"a3"]],"dumpB":[[12,"b3"],[15,"b4"],[17,"b2"],[22,"b1"],[26,"b1"],[29,"b1"],[33,"b3"]],"inter":["a0","a0","a3","a1","a3","a6","a3"],"inter2":["b3","b4","b2","b1","b1","b1","b3"]},{"a":[[8,8],[23,28]],"b":[[22,26],[28,35],[17,22],[12,19]],"dumpA":[[8,"a0"],[9,null],[23,"a1"],[29,null]],"dumpB":[[12,"b3"],[17,"b2"],[20,"b2"],[22,"b0"],[23,"b0"],[27,null],[28,"b1"],[36,null]],"inter":["a1"],"inter2":["b0","b0","b1"]},{"a":[[26,30]],"b":[[9,12],[18,19],[5,5],[5,1114111],[17,27],[16,17],[24,1114111]],"dumpA":[[26,"a0"],[31,null]],"dumpB":[[5,"b3"],[6,null],[9,"b0"],[13,null],[16,"b5"],[17,"b4"],[18,"b1"],[20,"b3"],[24,"b6"],[28,"b3"]],"inter":["a0"],"inter2":["b6","b3"]},{"a":[[21,23],[18,21],[7,16]],"b":[[15,15],[6,6]],"dumpA":[[7,"a2"],[17,null],[18,"a1"],[21,"a0"],[22,"a0"],[24,null]],"dumpB":[[6,"b1"],[7,null],[15,"b0"],[16,null]],"inter":["a2"],"inter2":["b0"]},{"a":[[4,4],[4,14],[11,16],[18,23],[19,19]],"b":[[10,1114111],[28,37],[21,31]],"dumpA":[[4,"a1"],[5,"a1"],[11,"a2"],[15,"a2"],[17,null],[18,"a3"],[19,"a4"],[20,"a3"],[24,null]],"dumpB":[[10,"b0"],[21,"b2"],[28,"b1"],[32,"b1"],[38,"b0"]],"inter":["a1","a2","a2","a3","a4","a3"],"inter2":["b0","b2"]},{"a":[[7,7],[4,8],[20,24],[16,17],[15,16],[12,16],[26,26]],"b":[[28,28],[6,11]],"dumpA":[[4,"a1"],[7,"a0"],[8,"a1"],[9,null],[12,"a5"],[15,"a4"],[16,"a3"],[17,"a3"],[18,null],[20,"a2"],[25,null],[26,"a6"],[27,null]],"dumpB":[[6,"b1"],[12,null],[28,"b0"],[29,null]],"inter":["a1","a0","a1"],"inter2":["b1"]},{"a":[[10,1114111],[25,27]],"b":[[4,14],[1,4],[15,15],[8,16],[10,10]],"dumpA":[[10,"a0"],[25,"a1"],[28,"a0"]],"dumpB":[[1,"b1"],[4,"b0"],[5,"b0"],[8,"b3"],[10,"b4"],[11,"b3"],[15,"b2"],[16,"b3"],[17,null]],"inter":["a0"],"inter2":["b3","b4","b3","b2","b3"]},{"a":[[17,18],[18,1114111],[4,6],[20,21],[7,1114111],[3,3]],"b":[[11,11],[4,5],[3,8],[22,24]],"dumpA":[[3,"a5"],[4,"a2"],[7,"a4"],[17,"a0"],[18,"a1"],[19,"a1"],[20,"a3"],[22,"a1"]],"dumpB":[[3,"b2"],[4,"b1"],[6,"b2"],[9,null],[11,"b0"],[12,null],[22,"b3"],[25,null]],"inter":["a5","a2","a4","a3","a1"],"inter2":["b2","b1","b2","b0","b3"]},{"a":[[16,27],[13,24],[15,15],[12,12]],"b":[[18,28],[25,1114111],[23,31],[26,27],[19,25],[16,18]],"dumpA":[[12,"a3"],[13,"a1"],[15,"a2"],[16,"a0"],[25,"a0"],[28,null]],"dumpB":[[16,"b5"],[18,"b0"],[19,"b4"],[23,"b2"],[25,"b1"],[26,"b3"],[28,"b1"],[29,"b1"],[32,"b1"]],"inter":["a2","a0","a0"],"inter2":["b5","b0","b4","b2","b1","b3"]},{"a":[[7,7],[20,30],[23,26],[25,30],[17,20]],"b":[[25,34],[21,23],[19,26],[8,15],[18,27]],"dumpA":[[7,"a0"],[8,null],[17,"a4"],[20,"a1"],[21,"a1"],[23,"a2"],[25,"a3"],[27,"a1"],[31,null]],"dumpB":[[8,"b3"],[16,null],[18,"b4"],[19,"b2"],[21,"b1"],[24,"b2"],[25,"b0"],[27,"b0"],[28,"b0"],[35,null]],"inter":["a4","a1","a1","a2","a3","a1"],"inter2":["b4","b2","b1","b2","b0","b0","b0"]},{"a":[[15,24],[16,16],[14,25],[10,19]],"b":[[19,30],[18,27],[29,37]],"dumpA":[[10,"a3"],[14,"a2"],[15,"a0"],[16,"a1"],[17,"a0"],[20,"a0"],[25,"a2"],[26,null]],"dumpB":[[18,"b1"],[19,"b0"],[28,"b0"],[29,"b2"],[31,"b2"],[38,null]],"inter":["a0","a0","a2"],"inter2":["b1","b0"]},{"a":[[25,28],[6,15]],"b":[[23,24],[2,8],[28,39],[29,30],[25,27]],"dumpA":[[6,"a1"],[16,null],[25,"a0"],[29,null]],"dumpB":[[2,"b1"],[9,null],[23,"b0"],[25,"b4"],[28,"b2"],[29,"b3"],[31,"b2"],[40,null]],"inter":["a1","a0"],"inter2":["b1","b0","b4","b2"]},{"a":[[10,21],[8,8],[5,14],[14,16],[21,1114111],[22,27],[24,29]],"b":[[9,16],[11,18],[21,21]],"dumpA":[[5,"a2"],[8,"a1"],[9,"a2"],[10,"a0"],[14,"a3"],[15,"a0"],[17,"a0"],[21,"a4"],[22,"a5"],[24,"a6"],[28,"a4"],[30,"a4"]],"dumpB":[[9,"b0"],[11,"b1"],[17,"b1"],[19,null],[21,"b2"],[22,null]],"inter":["a1","a2","a0","a3","a0","a0","a4"],"inter2":["b0","b1","b1","b2"]},{"a":[[27,28],[6,17]],"b":[[12,18],[15,25],[13,20],[1,8]],"dumpA":[[6,"a1"],[18,null],[27,"a0"],[29,null]],"dumpB":[[1,"b3"],[9,null],[12,"b0"],[13,"b2"],[15,"b1"],[19,"b1"],[21,"b1"],[26,null]],"inter":["a1"],"inter2":["b3","b0","b2","b1"]},{"a":[[8,15],[8,11],[0,0],[7,15],[27,30]],"b":[[17,27]],"dumpA":[[0,"a2"],[1,null],[7,"a3"],[8,"a1"],[12,"a0"],[16,null],[27,"a4"],[31,null]],"dumpB":[[17,"b0"],[28,null]],"inter":["a4"],"inter2":["b0"]},{"a":[[16,27],[19,21],[11,21],[28,39],[18,20]],"b":[[6,11],[17,19],[3,10],[1,9],[11,18]],"dumpA":[[11,"a2"],[16,"a0"],[18,"a4"],[19,"a1"],[21,"a1"],[22,"a0"],[28,"a3"],[40,null]],"dumpB":[[1,"b3"],[3,"b2"],[6,"b0"],[10,"b0"],[11,"b4"],[12,"b4"],[17,"b1"],[19,"b1"],[20,null]],"inter":["a2","a0","a4","a1"],"inter2":["b0","b4","b4","b1","b1"]},{"a":[[12,14],[18,25],[15,21],[0,7],[14,1114111]],"b":[[1,5],[8,11]],"dumpA":[[0,"a3"],[8,null],[12,"a0"],[14,"a4"],[15,"a2"],[18,"a1"],[22,"a1"],[26,"a4"]],"dumpB":[[1,"b0"],[6,null],[8,"b1"],[12,null]],"inter":["a3"],"inter2":["b0"]},{"a":[[13,15],[5,5]],"b":[[21,31]],"dumpA":[[5,"a1"],[6,null],[13,"a0"],[16,null]],"dumpB":[[21,"b0"],[32,null]],"inter":[],"inter2":[]},{"a":[[16,26]],"b":[[29,35],[19,28],[5,10]],"dumpA":[[16,"a0"],[27,null]],"dumpB":[[5,"b2"],[11,null],[19,"b1"],[29,"b0"],[36,null]],"inter":["a0"],"inter2":["b1"]},{"a":[[29,33],[14,1114111],[9,9],[9,13],[23,23],[8,17]],"b":[[10,20],[6,1114111],[9,15],[4,10],[23,32]],"dumpA":[[8,"a5"],[9,"a3"],[10,"a3"],[14,"a1"],[18,"a1"],[23,"a4"],[24,"a1"],[29,"a0"],[34,"a1"]],"dumpB":[[4,"b3"],[6,"b1"],[9,"b2"],[10,"b0"],[11,"b0"],[16,"b0"],[21,"b1"],[23,"b4"],[33,"b1"]],"inter":["a5","a3","a3","a1","a1","a4","a1","a0","a1"],"inter2":["b1","b2","b0","b0","b0","b1","b4","b1"]},{"a":[[1,2],[8,13],[10,12],[12,17]],"b":[[19,1114111],[9,17]],"dumpA":[[1,"a0"],[3,null],[8,"a1"],[10,"a2"],[12,"a3"],[13,"a1"],[14,"a3"],[18,null]],"dumpB":[[9,"b1"],[18,null],[19,"b0"]],"inter":["a1","a2","a3","a1","a3"],"inter2":["b1"]},{"a":[[8,1114111],[11,18],[26,37],[19,1114111],[20,26],[23,31],[24,28]],"b":[[18,26],[17,17]],"dumpA":[[8,"a0"],[11,"a1"],[19,"a3"],[20,"a4"],[23,"a5"],[24,"a6"],[26,"a2"],[27,"a2"],[29,"a2"],[32,"a2"],[38,"a0"]],"dumpB":[[17,"b1"],[18,"b0"],[27,null]],"inter":["a1","a3","a4","a5","a6","a2"],"inter2":["b1","b0"]},{"a":[[12,21],[24,33]],"b":[[7,13],[1,1114111]],"dumpA":[[12,"a0"],[22,null],[24,"a1"],[34,null]],"dumpB":[[1,"b1"],[7,"b0"],[14,"b1"]],"inter":["a0","a1"],"inter2":["b0","b1"]},{"a":[[7,14],[21,22],[11,19],[9,16],[28,1114111]],"b":[[20,22],[20,28],[19,19],[9,19],[20,29],[25,36]],"dumpA":[[7,"a0"],[9,"a3"],[11,"a2"],[15,"a2"],[17,"a2"],[20,null],[21,"a1"],[23,null],[28,"a4"]],"dumpB":[[9,"b3"],[19,"b2"],[20,"b4"],[23,"b1"],[25,"b5"],[29,"b4"],[30,"b5"],[37,null]],"inter":["a0","a3","a2","a2","a2","a1","a4"],"inter2":["b3","b2","b4","b5","b4","b5"]},{"a":[[4,6],[13,20],[23,30]],"b":[[0,9],[16,18],[28,34],[21,23]],"dumpA":[[4,"a0"],[7,null],[13,"a1"],[21,null],[23,"a2"],[31,null]],"dumpB":[[0,"b0"],[10,null],[16,"b1"],[19,null],[21,"b3"],[24,null],[28,"b2"],[35,null]],"inter":["a0","a1","a2"],"inter2":["b0","b1","b3","b2"]},{"a":[[12,19],[12,13],[24,1114111]],"b":[[8,9],[5,13],[10,18]],"dumpA":[[12,"a1"],[14,"a0"],[20,null],[24,"a2"]],"dumpB":[[5,"b1"],[8,"b0"],[10,"b2"],[14,"b2"],[19,null]],"inter":["a1","a0"],"inter2":["b2","b2"]},{"a":[[26,36]],"b":[[18,24],[10,1114111],[18,21],[24,35],[9,13]],"dumpA":[[26,"a0"],[37,null]],"dumpB":[[9,"b4"],[10,"b1"],[14,"b1"],[18,"b2"],[22,"b0"],[24,"b3"],[25,"b1"],[36,"b1"]],"inter":["a0"],"inter2":["b1","b1"]},{"a":[[1,6],[2,1114111],[5,16],[6,12],[21,21]],"b":[[15,19]],"dumpA":[[1,"a0"],[2,"a1"],[5,"a2"],[6,"a3"],[7,"a1"],[13,"a1"],[17,"a1"],[21,"a4"],[22,"a1"]],"dumpB":[[15,"b0"],[20,null]],"inter":["a1","a1"],"inter2":["b0"]}]`

type oracleCase struct {
	A      [][2]int `json:"a"`
	B      [][2]int `json:"b"`
	DumpA  [][2]any `json:"dumpA"`
	DumpB  [][2]any `json:"dumpB"`
	Inter  []string `json:"inter"`
	Inter2 []string `json:"inter2"`
}

func buildOracleClass(prefix string, ops [][2]int) *SimplifiedRegexCharacterClass {
	c := NewSimplifiedRegexCharacterClass(&Flags{})
	for i, op := range ops {
		c.addRange(op[0], op[1], &Character{Raw: fmt.Sprintf("%s%d", prefix, i)})
	}
	return c
}

func dumpClass(c *SimplifiedRegexCharacterClass) [][2]any {
	out := [][2]any{}
	for _, e := range c.contents {
		var id any
		if e.value != nil {
			id = e.value.NodeRaw()
		}
		out = append(out, [2]any{float64(e.key), id})
	}
	return out
}

func ids(nodes []Node) []string {
	out := []string{}
	for _, n := range nodes {
		out = append(out, n.NodeRaw())
	}
	return out
}

func TestSimplifiedRegexCharacterClassMatchesRedBlackTree(t *testing.T) {
	var cases []oracleCase
	if err := json.Unmarshal([]byte(simplifiedCharacterClassOracle), &cases); err != nil {
		t.Fatal(err)
	}
	x := uint32(2463534242)
	rnd := func(n uint32) int {
		x ^= x << 13
		x ^= x >> 17
		x ^= x << 5
		return int(x % n)
	}
	for ci, expected := range cases {
		mk := func() [][2]int {
			var ops [][2]int
			n := 1 + rnd(7)
			for i := 0; i < n; i++ {
				from := rnd(30)
				to := from + rnd(12)
				if rnd(10) == 0 {
					to = maxCodePointOfClass
				}
				if rnd(12) == 0 {
					// as in the generator: a no-op draw kept to stay in step
				}
				ops = append(ops, [2]int{from, to})
			}
			return ops
		}
		opsA := mk()
		opsB := mk()
		if !reflect.DeepEqual(opsA, expected.A) || !reflect.DeepEqual(opsB, expected.B) {
			t.Fatalf("case %d: generator out of step: %v %v", ci, opsA, opsB)
		}
		a := buildOracleClass("a", opsA)
		b := buildOracleClass("b", opsB)
		if got := dumpClass(a); !reflect.DeepEqual(got, expected.DumpA) {
			t.Errorf("case %d: dump a = %v, want %v", ci, got, expected.DumpA)
		}
		if got := dumpClass(b); !reflect.DeepEqual(got, expected.DumpB) {
			t.Errorf("case %d: dump b = %v, want %v", ci, got, expected.DumpB)
		}
		if got := ids(b.FindIntersections(a)); !reflect.DeepEqual(got, expected.Inter) {
			t.Errorf("case %d: b.findIntersections(a) = %v, want %v", ci, got, expected.Inter)
		}
		if got := ids(a.FindIntersections(b)); !reflect.DeepEqual(got, expected.Inter2) {
			t.Errorf("case %d: a.findIntersections(b) = %v, want %v", ci, got, expected.Inter2)
		}
	}
}

// parseClassElements parses `/[...]/flags` and returns its flags and elements.
func parseClassElements(t *testing.T, source string) (*Flags, []Node) {
	t.Helper()
	literal, err := ParseRegExpLiteral(source)
	if err != nil {
		t.Fatal(err)
	}
	class := literal.Pattern.Alternatives[0].Elements[0].(*CharacterClass)
	return literal.Flags, class.Elements
}

// duplicatesOf mirrors the loop of S5869 over one character class.
func duplicatesOf(t *testing.T, source string) []string {
	flags, elements := parseClassElements(t, source)
	var duplicates []Node
	has := func(n Node) bool {
		for _, d := range duplicates {
			if d == n {
				return true
			}
		}
		return false
	}
	characterClass := NewSimplifiedRegexCharacterClass(flags)
	for _, element := range elements {
		intersections := NewSimplifiedRegexCharacterClass(flags, element).FindIntersections(characterClass)
		if len(intersections) > 0 {
			for _, intersection := range intersections {
				if !has(intersection) {
					duplicates = append(duplicates, intersection)
				}
			}
			if !has(element) {
				duplicates = append(duplicates, element)
			}
		}
		characterClass.Add(element)
	}
	out := []string{}
	for _, d := range duplicates {
		out = append(out, d.NodeRaw())
	}
	return out
}

// TestSimplifiedRegexCharacterClassDuplicates checks the duplicates S5869 finds in
// one character class, with the expected values produced by running the real
// simplified-regex-character-class.ts (SonarJS 7d097df4, run with bun, regexpp
// 4.12.2, functional-red-black-tree 1.0.1) over the same patterns with the loop of
// S5869's rule.ts.
func TestSimplifiedRegexCharacterClassDuplicates(t *testing.T) {
	for _, c := range []struct {
		source string
		want   []string
	}{
		{`/[a-z]/`, []string{}},
		{`/[a-zA-Z]/`, []string{}},
		{`/[a-za]/`, []string{"a-z", "a"}},
		{`/[aa]/`, []string{"a", "a"}},
		{`/[\d0-9]/`, []string{"\\d", "0-9"}},
		{`/[\w\d]/`, []string{"\\w", "\\d"}},
		{`/[\s\S]/`, []string{}},
		{`/[\w\W]/`, []string{}},
		{`/[\d\D]/`, []string{}},
		{`/[a-zA-Z]/i`, []string{"a-z", "A-Z"}},
		{`/[a-c]/i`, []string{}},
		{`/[aA]/i`, []string{"a", "A"}},
		{`/[a-c0-9\W]/`, []string{}},
		{`/[\Sx]/`, []string{"\\S", "x"}},
		{`/[a-z\w]/`, []string{"a-z", "\\w"}},
		{`/[a-zA-Z0-9_\w]/`, []string{"0-9", "A-Z", "_", "a-z", "\\w"}},
		{`/[\s ]/`, []string{"\\s", " "}},
		{`/[\s\t]/`, []string{"\\s", "\\t"}},
		{`/[\s\u00a0]/`, []string{}},
		{`/[\s\u00a0]/u`, []string{"\\s", "\\u00a0"}},
		{`/[\D5]/`, []string{}},
		{`/[\D5]/u`, []string{}},
		{`/[\D\xe9]/u`, []string{"\\D", "\\xe9"}},
		{`/[\W\xb5]/u`, []string{}},
		{`/[\W\xb5]/`, []string{"\\W", "\\xb5"}},
		{`/[\Wa]/`, []string{}},
		{`/[\Wa]/i`, []string{}},
		{`/[\Wa]/iu`, []string{}},
		{`/[ß\u0053]/iu`, []string{"ß", "\\u0053"}},
		{`/[ßs]/iu`, []string{"ß", "s"}},
		{`/[ſs]/iu`, []string{"ſ", "s"}},
		{`/[ſs]/i`, []string{}},
		{`/[Σσς]/iu`, []string{"Σ", "σ", "ς"}},
		{`/[Kk\u212a]/iu`, []string{"K", "k", "\\u212a"}},
		{`/[a-fA-F0-9a-f]/`, []string{"a-f", "a-f"}},
		{`/[0-9\d]/u`, []string{"0-9", "\\d"}},
		{`/[\d\D5-9]/u`, []string{"\\d", "5-9"}},
		{`/[\w-]/`, []string{}},
		{`/[a-b-]/`, []string{}},
		{`/[+--]/`, []string{}},
		{`/[\u{1F600}-\u{1F64F}\u{1F601}]/u`, []string{"\\u{1F600}-\\u{1F64F}", "\\u{1F601}"}},
		{`/[a-d b-e]/`, []string{"a-d", "b-e"}},
		{`/[a-dx-z\w]/`, []string{"a-d", "x-z", "\\w"}},
		{`/[\SA-Z]/`, []string{"\\S", "A-Z"}},
		{`/[\S\s]/u`, []string{}},
		{`/[\S\s]/i`, []string{}},
		{`/[x\w\x78]/`, []string{"x", "\\w", "\\x78"}},
		{`/[a\u0061]/`, []string{"a", "\\u0061"}},
		{`/[\0\x00]/`, []string{"\\0", "\\x00"}},
		{`/[a-za-z]/`, []string{"a-z", "a-z"}},
	} {
		got := duplicatesOf(t, c.source)
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: duplicates %q, want %q", c.source, got, c.want)
		}
	}
}

func TestJSCaseMappingFirstCodePoint(t *testing.T) {
	for _, c := range []struct{ in, upper, lower int }{
		{'a', 'A', 'a'},
		{'A', 'A', 'a'},
		{0xdf, 'S', 0xdf},     // ß.toUpperCase() is "SS"
		{0x149, 0x2bc, 0x149}, // ŉ.toUpperCase() is "ʼN"
		{0x3c3, 0x3a3, 0x3c3},
		{0x131, 'I', 0x131}, // dotless i
		{0x1f80, 0x1f08, 0x1f80},
	} {
		if got := jsUpperFirst(c.in); got != c.upper {
			t.Errorf("upper(%#x) = %#x, want %#x", c.in, got, c.upper)
		}
		if got := jsLowerFirst(c.in); got != c.lower {
			t.Errorf("lower(%#x) = %#x, want %#x", c.in, got, c.lower)
		}
	}
}
