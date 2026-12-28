package lyx_test

import (
	"testing"

	"github.com/pg-sharding/lyx/lyx"

	"github.com/stretchr/testify/assert"
)

func TestSimpleInsert(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query string
		exp   []int
		err   error
	}

	for i, tt := range []tcase{

		{
			query: `INSERT INTO lol.kek
			(
			 id,
			 info,
			 bytes
			 )
			VALUES(2822, ROW('none', '0'), ''::bytea);`,
			exp: []int{
				lyx.INSERT,
				lyx.INTO,
				lyx.IDENT,
				lyx.TDOT,
				lyx.IDENT,
				lyx.TOPENBR,
				lyx.IDENT,
				lyx.TCOMMA,
				lyx.IDENT,
				lyx.TCOMMA,
				lyx.IDENT,
				lyx.TCLOSEBR,
				lyx.VALUES,
				lyx.TOPENBR,
				lyx.ICONST,
				lyx.TCOMMA,
				lyx.ROW,
				lyx.TOPENBR,
				lyx.SCONST,
				lyx.TCOMMA,
				lyx.SCONST,
				lyx.TCLOSEBR,
				lyx.TCOMMA,
				lyx.SCONST,
				lyx.TYPECAST,
				lyx.IDENT,
				lyx.TCLOSEBR,
				lyx.TSEMICOLON,
			},
		},
		{
			query: `INSERT INTO test_table (id, test_field) values (560, 15622159703929188019)`,
			exp: []int{
				lyx.INSERT,
				lyx.INTO,
				lyx.IDENT,
				lyx.TOPENBR,
				lyx.IDENT,
				lyx.TCOMMA,
				lyx.IDENT,
				lyx.TCLOSEBR,
				lyx.VALUES,
				lyx.TOPENBR,
				lyx.ICONST,
				lyx.TCOMMA,
				lyx.SCONST,
				lyx.TCLOSEBR,
			},
		},
	} {
		t := lyx.NewStringTokenizer(tt.query)
		var res []int
		for {
			v := t.LexT()
			if v == 0 {
				break
			}
			res = append(res, v)
		}

		assert.Equal(tt.exp, res, "test %d: %+v,", i, tt.query)
	}
}

func TestSimple(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query string
		exp   []int
		err   error
	}

	for i, tt := range []tcase{
		{
			query: `
			select 'ziziz' 
			`,
			exp: []int{lyx.SELECT, lyx.SCONST},
			err: nil,
		},
		{
			query: `
			select 1- 1
			`,
			exp: []int{lyx.SELECT, lyx.ICONST, lyx.TMINUS, lyx.ICONST},
			err: nil,
		},
		{
			query: `
			select 1-1
			`,
			exp: []int{lyx.SELECT, lyx.ICONST, lyx.TMINUS, lyx.ICONST},
			err: nil,
		},
		{
			query: `
			select 'ziziz'`,
			exp: []int{lyx.SELECT, lyx.SCONST},
			err: nil,
		},
		{
			query: `
			select 'ziziz'  as 'ziziiz'
			`,
			exp: []int{lyx.SELECT, lyx.SCONST, lyx.AS, lyx.SCONST},
			err: nil,
		},
		{
			query: `
			select ('ziziz')`,
			exp: []int{lyx.SELECT, lyx.TOPENBR, lyx.SCONST, lyx.TCLOSEBR},
			err: nil,
		},

		{
			query: `
			select 'z''v'`,
			exp: []int{lyx.SELECT, lyx.SCONST},
			err: nil,
		},

		{
			query: `
			select 'ojiew "asa" = ''lala'''`,
			exp: []int{lyx.SELECT, lyx.SCONST},
			err: nil,
		},

		{
			query: `
			select 'ojiew "asa" = ''lala'' fdok'`,
			exp: []int{lyx.SELECT, lyx.SCONST},
			err: nil,
		},
		{
			query: `
			select 'ziziz "kfkf" ' 'ojiew "ass" = ''lala'''`,
			exp: []int{lyx.SELECT, lyx.SCONST, lyx.SCONST},
			err: nil,
		},
		{
			query: `
			select 'ziziz "kfkf" ' 'ojiew "ass" = ''lala''' 'ojiew "asa" = ''lala'''`,
			exp: []int{lyx.SELECT, lyx.SCONST, lyx.SCONST, lyx.SCONST},
			err: nil,
		},
		{
			query: `
			select 1
			`,
			exp: []int{lyx.SELECT, lyx.ICONST},
			err: nil,
		},
		{
			query: `
			14
			`,
			exp: []int{lyx.ICONST},
			err: nil,
		},
		{
			query: `
			$14
			`,
			exp: []int{lyx.PARAM},
			err: nil,
		},
		// https://github.com/postgres/postgres/blob/2f094e7/src/backend/parser/scan.l#L364
		{
			query: `
			',()[].;:|+-*/%^<>='
			`,
			exp: []int{lyx.SCONST},
			err: nil,
		},
		{
			query: `SELECT coalesce(1, 2)
			`,
			exp: []int{lyx.SELECT, lyx.COALESCE, lyx.TOPENBR, lyx.ICONST, lyx.TCOMMA, lyx.ICONST, lyx.TCLOSEBR},
			err: nil,
		},
		{
			query: `
			'$14'
			`,
			exp: []int{lyx.SCONST},
			err: nil,
		},
		{
			query: `
			select /*jjiewjow*/ 1
			`,
			exp: []int{lyx.SELECT, lyx.ICONST},
			err: nil,
		},
		{
			query: `select pg_is_in_recovery() from tt /* __spqr__target_session_attrs: smart-read-write */`,
			exp:   []int{lyx.SELECT, lyx.IDENT, lyx.TOPENBR, lyx.TCLOSEBR, lyx.FROM, lyx.IDENT},
			err:   nil,
		},
		{
			query: `
			select /*jjiewjow*/ 1 /* joidwejiwe */ + 2
			`,
			exp: []int{lyx.SELECT, lyx.ICONST, lyx.TPLUS, lyx.ICONST},
			err: nil,
		},
		{
			query: `
			select /*jjiewjow****/1
			`,
			exp: []int{lyx.SELECT, lyx.ICONST},
			err: nil,
		},
		{
			query: `
			update table x set i = 19;
			`,
			exp: []int{lyx.UPDATE, lyx.TABLE, lyx.IDENT, lyx.SET, lyx.IDENT, lyx.TEQ, lyx.ICONST, lyx.TSEMICOLON},
			err: nil,
		},
		{
			query: `
			select * from xx where i = 1 order by i;
			`,
			exp: []int{lyx.SELECT, lyx.TMUL, lyx.FROM, lyx.IDENT, lyx.WHERE, lyx.IDENT, lyx.TEQ, lyx.ICONST, lyx.ORDER, lyx.BY, lyx.IDENT, lyx.TSEMICOLON},
			err: nil,
		},
		{
			query: `
			select * from xx where i + j != 1;
			`,
			exp: []int{lyx.SELECT, lyx.TMUL, lyx.FROM, lyx.IDENT, lyx.WHERE, lyx.IDENT, lyx.TPLUS, lyx.IDENT, lyx.TNOT_EQUALS, lyx.ICONST, lyx.TSEMICOLON},
			err: nil,
		},
		{
			query: `
			SELECT kind, sum(len) AS
			 total FROM films GROUP BY kind;
			`,
			exp: []int{
				lyx.SELECT, lyx.IDENT, lyx.TCOMMA,
				lyx.IDENT, lyx.TOPENBR, lyx.IDENT, lyx.TCLOSEBR, lyx.AS, lyx.IDENT,
				lyx.FROM, lyx.IDENT, lyx.GROUP, lyx.BY, lyx.IDENT, lyx.TSEMICOLON},
			err: nil,
		},
		{
			query: `
			PREPARE P(TEXT) AS SELECT $1
			`,
			exp: []int{
				lyx.PREPARE, lyx.IDENT,
				lyx.TOPENBR, lyx.TEXT_P,
				lyx.TCLOSEBR, lyx.AS, lyx.SELECT, lyx.PARAM,
			},
			err: nil,
		},
		{
			query: `
			INSERT INTO xx VALUES
				(1,2,'gyuguy');
			`,
			exp: []int{
				lyx.INSERT, lyx.INTO, lyx.IDENT,
				lyx.VALUES,
				lyx.TOPENBR,
				lyx.ICONST, lyx.TCOMMA, lyx.ICONST, lyx.TCOMMA, lyx.SCONST,
				lyx.TCLOSEBR, lyx.TSEMICOLON},
			err: nil,
		},
		{
			query: `INSERT INTO films (code, title, did, date_prod, kind)
			VALUES ('T_601', 'Yojimbo', 106, '1961-06-16', 'Drama');`,
			exp: []int{
				lyx.INSERT, lyx.INTO, lyx.IDENT,

				lyx.TOPENBR,

				lyx.IDENT,

				lyx.TCOMMA,
				lyx.IDENT,

				lyx.TCOMMA,
				lyx.IDENT,

				lyx.TCOMMA,
				lyx.IDENT,

				lyx.TCOMMA,
				lyx.IDENT,

				lyx.TCLOSEBR,
				lyx.VALUES,
				lyx.TOPENBR,
				lyx.SCONST,

				lyx.TCOMMA,
				lyx.SCONST,

				lyx.TCOMMA,
				lyx.ICONST,

				lyx.TCOMMA,
				lyx.SCONST,

				lyx.TCOMMA,
				lyx.SCONST,

				lyx.TCLOSEBR, lyx.TSEMICOLON},
			err: nil,
		},
		{
			query: `
			UPDATE customer1
			SET c_balance= -4755.000000
			`,
			exp: []int{
				lyx.UPDATE, lyx.IDENT, lyx.SET,
				lyx.IDENT, lyx.TEQ, lyx.SCONST,
			},
			err: nil,
		},
		{
			query: `
			SELECT 1 UNION SELECT 2
			`,
			exp: []int{
				lyx.SELECT, lyx.ICONST, lyx.UNION, lyx.SELECT, lyx.ICONST,
			},
			err: nil,
		},
		{
			query: `
			SELECT * FROM t UNION ALL SELECT * FROM a
			`,
			exp: []int{
				lyx.SELECT, lyx.TMUL, lyx.FROM, lyx.IDENT, lyx.UNION, lyx.ALL, lyx.SELECT, lyx.TMUL, lyx.FROM, lyx.IDENT,
			},
			err: nil,
		},
		{
			query: `select 1; select 2;`,
			exp: []int{
				lyx.SELECT,
				lyx.ICONST,
				lyx.TSEMICOLON,
				lyx.SELECT,
				lyx.ICONST,
				lyx.TSEMICOLON,
			},
		},
		{
			query: `create table "xxx" ( i int )`,
			exp: []int{
				lyx.CREATE,
				lyx.TABLE,
				lyx.IDENT,
				lyx.TOPENBR,
				lyx.IDENT,
				lyx.INT_P,
				lyx.TCLOSEBR,
			},
		},
		{
			query: `create table "xx-x" ( i int )`,
			exp: []int{
				lyx.CREATE,
				lyx.TABLE,
				lyx.IDENT,
				lyx.TOPENBR,
				lyx.IDENT,
				lyx.INT_P,
				lyx.TCLOSEBR,
			},
		},
		{
			query: `create table sh.'xx-x' ( i int )`,
			exp: []int{
				lyx.CREATE,
				lyx.TABLE,
				lyx.IDENT,
				lyx.TDOT,
				lyx.SCONST,
				lyx.TOPENBR,
				lyx.IDENT,
				lyx.INT_P,
				lyx.TCLOSEBR,
			},
		},
		{
			query: `DROP table sh.'xxx'`,
			exp: []int{
				lyx.DROP,
				lyx.TABLE,
				lyx.IDENT,
				lyx.TDOT,
				lyx.SCONST,
			},
		},
		{
			query: `CREATE TABLE a
			(d TIMESTAMP WITHOUT TIME ZONE)`,
			exp: []int{
				lyx.CREATE,
				lyx.TABLE,
				lyx.IDENT,
				lyx.TOPENBR,
				lyx.IDENT,
				lyx.TIMESTAMP,
				lyx.WITHOUT,
				lyx.TIME,
				lyx.ZONE,
				lyx.TCLOSEBR,
			},
		},
		{
			query: `SELECT * FROM t TABLESAMPLE SYSTEM (1.0)`,
			exp: []int{
				lyx.SELECT,
				lyx.TMUL,
				lyx.FROM,
				lyx.IDENT,
				lyx.TABLESAMPLE,
				lyx.IDENT,
				lyx.TOPENBR,
				lyx.SCONST,
				lyx.TCLOSEBR,
			},
		},
	} {
		t := lyx.NewStringTokenizer(tt.query)
		var res []int
		for {
			v := t.LexT()
			if v == 0 {
				break
			}
			res = append(res, v)
		}

		assert.Equal(tt.exp, res, "test %d: %+v,", i, tt.query)
	}
}

func TestWindowSpec(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query string
		exp   []int
		err   error
	}

	for i, tt := range []tcase{
		{
			query: `select bool_and(l.id is not null) over (rows unbounded preceding) as contiguous
                        from candidates`,
			exp: []int{
				lyx.SELECT,
				lyx.IDENT,
				lyx.TOPENBR,
				lyx.IDENT,
				lyx.TDOT,
				lyx.IDENT,
				lyx.IS,
				lyx.NOT,
				lyx.NULL_P,
				lyx.TCLOSEBR,
				lyx.OVER,
				lyx.TOPENBR,
				lyx.ROWS,
				lyx.UNBOUNDED,
				lyx.PRECEDING,
				lyx.TCLOSEBR,
				lyx.AS,
				lyx.IDENT,
				lyx.FROM,
				lyx.IDENT,
			},
		},
		{
			query: `select bool_and(l.id is not null) over (rows unbounded following) as contiguous
                        from candidates`,
			exp: []int{
				lyx.SELECT,
				lyx.IDENT,
				lyx.TOPENBR,
				lyx.IDENT,
				lyx.TDOT,
				lyx.IDENT,
				lyx.IS,
				lyx.NOT,
				lyx.NULL_P,
				lyx.TCLOSEBR,
				lyx.OVER,
				lyx.TOPENBR,
				lyx.ROWS,
				lyx.UNBOUNDED,
				lyx.FOLLOWING,
				lyx.TCLOSEBR,
				lyx.AS,
				lyx.IDENT,
				lyx.FROM,
				lyx.IDENT,
			},
		},
		{
			query: `WITH checked_rows AS MATERIALIZED (
    SELECT id
    FROM queue_rows
    WINDOW AS (PARTITION BY internal_partition, queue_key)
), updated AS (
    UPDATE platform_outbox o
    SET status = 'waiting'::platform_outbox_status_type
)
SELECT 1;`,
			exp: []int{
				lyx.WITH,
				lyx.IDENT,
				lyx.AS,
				lyx.MATERIALIZED,
				lyx.TOPENBR,
				lyx.SELECT,
				lyx.IDENT,
				lyx.FROM,
				lyx.IDENT,
				lyx.WINDOW,
				lyx.AS,
				lyx.TOPENBR,
				lyx.PARTITION,
				lyx.BY,
				lyx.IDENT,
				lyx.TCOMMA,
				lyx.IDENT,
				lyx.TCLOSEBR,
				lyx.TCLOSEBR,
				lyx.TCOMMA,
				lyx.IDENT,
				lyx.AS,
				lyx.TOPENBR,
				lyx.UPDATE,
				lyx.IDENT,
				lyx.IDENT,
				lyx.SET,
				lyx.IDENT,
				lyx.TEQ,
				lyx.SCONST,
				lyx.TYPECAST,
				lyx.IDENT,
				lyx.TCLOSEBR,
				lyx.SELECT,
				lyx.ICONST,
				lyx.TSEMICOLON,
			},
		},
		{
			query: `SELECT sum(v) OVER w 
					FROM t 
					WINDOW w AS (
						ORDER BY x RANGE 
						BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW
					)`,
			exp: []int{
				lyx.SELECT,
				lyx.IDENT,
				lyx.TOPENBR,
				lyx.IDENT,
				lyx.TCLOSEBR,
				lyx.OVER,
				lyx.IDENT,
				lyx.FROM,
				lyx.IDENT,
				lyx.WINDOW,
				lyx.IDENT,
				lyx.AS,
				lyx.TOPENBR,
				lyx.ORDER,
				lyx.BY,
				lyx.IDENT,
				lyx.RANGE,
				lyx.BETWEEN,
				lyx.UNBOUNDED,
				lyx.PRECEDING,
				lyx.AND,
				lyx.CURRENT_P,
				lyx.ROW,
				lyx.TCLOSEBR,
			},
		},
	} {
		t := lyx.NewStringTokenizer(tt.query)
		var res []int
		for {
			v := t.LexT()
			if v == 0 {
				break
			}
			res = append(res, v)
		}

		assert.Equal(tt.exp, res, "test %d: %+v,", i, tt.query)
	}
}
