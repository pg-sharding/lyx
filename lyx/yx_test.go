package lyx_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/pg-sharding/lyx/lyx"

	"github.com/stretchr/testify/assert"
)

func TestSelectComplex(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query string
		exp   lyx.Node
		err   error
	}

	for _, tt := range []tcase{
		{
			query: `
				SELECT * FROM "exschema"."extable" WHERE id='83912839012903' AND utype='2' AND btype='sample' AND state = 0 AND is_something = true AND (keys @> '{reshke,denchick}' OR keys @> '{munakoiso,werelaxe,x4mmm}') AND c_id = 'trunk' ORDER BY entity_id asc;
				`,
			exp: &lyx.Select{

				TargetList: []lyx.Node{&lyx.AExprEmpty{}},
				FromClause: []lyx.FromClauseNode{&lyx.RangeVar{
					RelationName: "extable",
					SchemaName:   "exschema",
				},
				},

				Where: &lyx.AExprOp{
					Left: &lyx.AExprOp{
						Left: &lyx.AExprOp{
							Left: &lyx.AExprOp{
								Left: &lyx.AExprOp{
									Left: &lyx.AExprOp{
										Left: &lyx.AExprOp{
											Left: &lyx.ColumnRef{
												ColName: "id",
											},
											Right: &lyx.AExprSConst{
												Value: "83912839012903",
											},
											Op: "=",
										},
										Right: &lyx.AExprOp{
											Left: &lyx.ColumnRef{
												ColName: "utype",
											},
											Right: &lyx.AExprSConst{
												Value: "2",
											},
											Op: "=",
										},
										Op: "AND",
									},
									Right: &lyx.AExprOp{
										Left: &lyx.ColumnRef{
											ColName: "btype",
										},
										Right: &lyx.AExprSConst{
											Value: "sample",
										},
										Op: "=",
									},
									Op: "AND",
								},
								Right: &lyx.AExprOp{
									Left: &lyx.ColumnRef{
										ColName: "state",
									},
									Right: &lyx.AExprIConst{
										Value: 0,
									},
									Op: "=",
								},
								Op: "AND",
							},
							Right: &lyx.AExprOp{
								Left: &lyx.ColumnRef{
									ColName: "is_something",
								},
								Right: &lyx.AExprBConst{
									Value: true,
								},
								Op: "=",
							},
							Op: "AND",
						},
						Right: &lyx.AExprOp{
							Left: &lyx.ColumnRef{
								ColName: "keys",
							},
							Right: &lyx.AExprOp{
								Left: &lyx.AExprSConst{
									Value: "{reshke,denchick}",
								},
								Right: &lyx.AExprOp{
									Left: &lyx.ColumnRef{
										ColName: "keys",
									},
									Right: &lyx.AExprSConst{
										Value: "{munakoiso,werelaxe,x4mmm}",
									},
									Op: "@>",
								},
								Op: "OR",
							},
							Op: "@>",
						},
						Op: "AND",
					},
					Right: &lyx.AExprOp{
						Left: &lyx.ColumnRef{
							ColName: "c_id",
						},
						Right: &lyx.AExprSConst{
							Value: "trunk",
						},
						Op: "=",
					},
					Op: "AND",
				},
				SortClause: []lyx.Node{
					&lyx.SortBy{
						Node: &lyx.ColumnRef{
							ColName: "entity_id",
						},
					},
				},
			},

			err: nil,
		},

		{
			query: `
		SELECT *
		FROM "exschema"."extable"
		WHERE
			id='83912839012903'
			AND utype='2'
			AND btype='sample'
			AND state = 0
			AND is_something = true
			AND (keys @> '{reshke,denchick}' OR keys @> '{munakoiso,werelaxe,x4mmm}')
			AND c_id = 'trunk'
		ORDER BY entity_id asc;
				`,
			exp: &lyx.Select{

				TargetList: []lyx.Node{&lyx.AExprEmpty{}},
				FromClause: []lyx.FromClauseNode{&lyx.RangeVar{
					RelationName: "extable",
					SchemaName:   "exschema",
				},
				},
				Where: &lyx.AExprOp{
					Left: &lyx.AExprOp{
						Left: &lyx.AExprOp{
							Left: &lyx.AExprOp{
								Left: &lyx.AExprOp{
									Left: &lyx.AExprOp{
										Left: &lyx.AExprOp{
											Left: &lyx.ColumnRef{
												ColName: "id",
											},
											Right: &lyx.AExprSConst{
												Value: "83912839012903",
											},
											Op: "=",
										},
										Right: &lyx.AExprOp{
											Left: &lyx.ColumnRef{
												ColName: "utype",
											},
											Right: &lyx.AExprSConst{
												Value: "2",
											},
											Op: "=",
										},
										Op: "AND",
									},
									Right: &lyx.AExprOp{
										Left: &lyx.ColumnRef{
											ColName: "btype",
										},
										Right: &lyx.AExprSConst{
											Value: "sample",
										},
										Op: "=",
									},
									Op: "AND",
								},
								Right: &lyx.AExprOp{
									Left: &lyx.ColumnRef{
										ColName: "state",
									},
									Right: &lyx.AExprIConst{
										Value: 0,
									},
									Op: "=",
								},
								Op: "AND",
							},
							Right: &lyx.AExprOp{
								Left: &lyx.ColumnRef{
									ColName: "is_something",
								},
								Right: &lyx.AExprBConst{
									Value: true,
								},
								Op: "=",
							},
							Op: "AND",
						},
						Right: &lyx.AExprOp{
							Left: &lyx.ColumnRef{
								ColName: "keys",
							},
							Right: &lyx.AExprOp{
								Left: &lyx.AExprSConst{
									Value: "{reshke,denchick}",
								},
								Right: &lyx.AExprOp{
									Left: &lyx.ColumnRef{
										ColName: "keys",
									},
									Right: &lyx.AExprSConst{
										Value: "{munakoiso,werelaxe,x4mmm}",
									},
									Op: "@>",
								},
								Op: "OR",
							},
							Op: "@>",
						},
						Op: "AND",
					},
					Right: &lyx.AExprOp{
						Left: &lyx.ColumnRef{
							ColName: "c_id",
						},
						Right: &lyx.AExprSConst{
							Value: "trunk",
						},
						Op: "=",
					},
					Op: "AND",
				},

				SortClause: []lyx.Node{
					&lyx.SortBy{
						Node: &lyx.ColumnRef{
							ColName: "entity_id",
						},
					},
				},
			},
			err: nil,
		},
		{
			query: `
				SELECT * 
				FROM a
  				  LEFT JOIN (SELECT * FROM b) c ON a.id = c.id
			`,
			exp: &lyx.Select{
				FromClause: []lyx.FromClauseNode{&lyx.JoinExpr{
					Larg: &lyx.RangeVar{
						RelationName: "a",
					},
					Rarg: &lyx.SubSelect{
						Arg: &lyx.Select{
							FromClause: []lyx.FromClauseNode{
								&lyx.RangeVar{
									RelationName: "b",
								},
							},
							Where: &lyx.AExprEmpty{},
							TargetList: []lyx.Node{
								&lyx.AExprEmpty{},
							},
						},
						Alias: "c",
					},
					JoinQual: &lyx.AExprOp{
						Left: &lyx.ColumnRef{
							TableAlias: "a",
							ColName:    "id",
						},
						Right: &lyx.ColumnRef{
							TableAlias: "c",
							ColName:    "id",
						},
						Op: "=",
					},
				}},
				TargetList: []lyx.Node{
					&lyx.AExprEmpty{},
				},
				Where: &lyx.AExprEmpty{},
			},
			err: nil,
		},
		{
			query: `SELECT a.first, a.second, c.*
					FROM a
  				  	 LEFT JOIN (SELECT * FROM b) c ON a.id = c.id`,
			exp: &lyx.Select{
				FromClause: []lyx.FromClauseNode{&lyx.JoinExpr{
					Larg: &lyx.RangeVar{
						RelationName: "a",
					},
					Rarg: &lyx.SubSelect{
						Arg: &lyx.Select{
							FromClause: []lyx.FromClauseNode{
								&lyx.RangeVar{
									RelationName: "b",
								},
							},
							Where: &lyx.AExprEmpty{},
							TargetList: []lyx.Node{
								&lyx.AExprEmpty{},
							},
						},
						Alias: "c",
					},

					JoinQual: &lyx.AExprOp{
						Left: &lyx.ColumnRef{
							TableAlias: "a",
							ColName:    "id",
						},
						Right: &lyx.ColumnRef{
							TableAlias: "c",
							ColName:    "id",
						},
						Op: "=",
					},
				}},
				TargetList: []lyx.Node{
					&lyx.ColumnRef{
						ColName:    "first",
						TableAlias: "a",
					},
					&lyx.ColumnRef{
						ColName:    "second",
						TableAlias: "a",
					},
					&lyx.ColumnRef{
						ColName:    "*",
						TableAlias: "c",
					},
				},
				Where: &lyx.AExprEmpty{},
			},
			err: nil,
		},
		{
			query: `SELECT * FROM a WHERE (SELECT COUNT(*) FROM b) = 1`,
			exp: &lyx.Select{
				FromClause: []lyx.FromClauseNode{
					&lyx.RangeVar{
						RelationName: "a",
					},
				},
				TargetList: []lyx.Node{
					&lyx.AExprEmpty{},
				},
				Where: &lyx.AExprOp{
					Left: &lyx.SubLink{
						Type: lyx.ExprSubLink,
						SubSelect: &lyx.Select{
							FromClause: []lyx.FromClauseNode{
								&lyx.RangeVar{RelationName: "b"},
							},
							TargetList: []lyx.Node{
								&lyx.FuncApplication{
									Name: "COUNT",
								},
							},
							Where: &lyx.AExprEmpty{},
						},
					},
					Right: &lyx.AExprIConst{Value: 1},
					Op:    "=",
				},
			},
			err: nil,
		},
	} {
		tmp, _, err := lyx.Parse(tt.query)

		assert.NoError(err, "query %s", tt.query)

		assert.Equal(tt.exp, tmp[0], tt.query)
	}
}

func TestSelectDistinctFlag(t *testing.T) {
	for _, tt := range []struct {
		query    string
		distinct bool
	}{
		{"SELECT id FROM t", false},
		{"SELECT DISTINCT id FROM t", true},
		{"SELECT DISTINCT ON (id) id FROM t", true},
	} {
		nodes, _, err := lyx.Parse(tt.query)
		if assert.NoError(t, err, tt.query) && assert.Len(t, nodes, 1, tt.query) {
			assert.Equal(t, tt.distinct, nodes[0].(*lyx.Select).Distinct, tt.query)
		}
	}
}

func TestSelectDistinct(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query string
		exp   lyx.Node
		err   error
	}

	for _, tt := range []tcase{
		{
			query: "select count(distinct id) from a.b where other_id ~ 1337;",
			exp: &lyx.Select{
				TargetList: []lyx.Node{
					&lyx.FuncApplication{
						Name:     "count",
						Args:     []lyx.Node{&lyx.ColumnRef{ColName: "id"}},
						Distinct: true,
					},
				},
				FromClause: []lyx.FromClauseNode{
					&lyx.RangeVar{
						SchemaName:   "a",
						RelationName: "b",
					},
				},
				Where: &lyx.AExprOp{
					Left: &lyx.ColumnRef{
						ColName: "other_id",
					},
					Right: &lyx.AExprIConst{
						Value: 1337,
					},
					Op: "~",
				},
			},
			err: nil,
		},
	} {
		tmp, _, err := lyx.Parse(tt.query)

		assert.NoError(err, tt.query)

		assert.Equal(tt.exp, tmp[0], tt.query)
	}
}

func TestAclGrantRevoke(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query string
		exp   lyx.Node
		err   error
	}

	for _, tt := range []tcase{
		{
			query: `
			GRANT SELECT ON TABLE pp.'tt' TO pp2;
			`,
			exp: &lyx.Grant{},
			err: nil,
		},
	} {
		tmp, _, err := lyx.Parse(tt.query)

		assert.NoError(err, tt.query)

		assert.Equal(tt.exp, tmp[0], tt.query)
	}
}

func TestIntegerBoundaries(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query string
		exp   lyx.Node
		err   error
	}

	for _, tt := range []tcase{
		{
			query: `
			select * from table1 where aCol=1;
			`,
			exp: &lyx.Select{

				TargetList: []lyx.Node{&lyx.AExprEmpty{}},
				FromClause: []lyx.FromClauseNode{&lyx.RangeVar{
					RelationName: "table1",
				},
				},
				Where: &lyx.AExprOp{
					Left: &lyx.ColumnRef{
						ColName:    "aCol",
						TableAlias: "",
					},
					Right: &lyx.AExprIConst{
						Value: 1,
					},
					Op: "=",
				},
			},
			err: nil,
		},
		{
			query: `
			select 98765432123456789876543210;
			`,
			exp: &lyx.Select{
				Where: &lyx.AExprEmpty{},
				TargetList: []lyx.Node{
					&lyx.AExprSConst{
						Value: "98765432123456789876543210",
					},
				},
			},
		},
		{
			query: `
			select -98765432123456789876543212;
			`,
			exp: &lyx.Select{
				Where: &lyx.AExprEmpty{},
				TargetList: []lyx.Node{
					/* XXX: todo - negate operator */
					&lyx.AExprSConst{
						Value: "98765432123456789876543212",
					},
				},
			},
		},
		{
			query: `
			select * from table1 where aCol=9223372036854775807;
			`,
			exp: &lyx.Select{

				TargetList: []lyx.Node{&lyx.AExprEmpty{}},
				FromClause: []lyx.FromClauseNode{&lyx.RangeVar{
					RelationName: "table1",
				},
				},
				Where: &lyx.AExprOp{
					Left: &lyx.ColumnRef{
						ColName:    "aCol",
						TableAlias: "",
					},
					Right: &lyx.AExprIConst{
						Value: 9223372036854775807,
					},
					Op: "=",
				},
			},
			err: nil,
		},
		{
			query: `
			select * from table1 where aCol=-2;
			`,
			exp: &lyx.Select{

				TargetList: []lyx.Node{&lyx.AExprEmpty{}},
				FromClause: []lyx.FromClauseNode{&lyx.RangeVar{
					RelationName: "table1",
				},
				},
				Where: &lyx.AExprOp{
					Left: &lyx.ColumnRef{
						ColName:    "aCol",
						TableAlias: "",
					},
					Right: &lyx.AExprIConst{
						Value: -2,
					},
					Op: "=",
				},
			},
			err: nil,
		},
		{
			query: `
			select * from table1 where aCol= -2;
			`,
			exp: &lyx.Select{

				TargetList: []lyx.Node{&lyx.AExprEmpty{}},
				FromClause: []lyx.FromClauseNode{&lyx.RangeVar{
					RelationName: "table1",
				},
				},
				Where: &lyx.AExprOp{
					Left: &lyx.ColumnRef{
						ColName:    "aCol",
						TableAlias: "",
					},
					Right: &lyx.AExprIConst{
						Value: -2,
					},
					Op: "=",
				},
			},
			err: nil,
		},
		{
			query: `
			select * from table1 where aCol>= -2;
			`,
			exp: &lyx.Select{

				TargetList: []lyx.Node{&lyx.AExprEmpty{}},
				FromClause: []lyx.FromClauseNode{&lyx.RangeVar{
					RelationName: "table1",
				},
				},
				Where: &lyx.AExprOp{
					Left: &lyx.ColumnRef{
						ColName:    "aCol",
						TableAlias: "",
					},
					Right: &lyx.AExprIConst{
						Value: -2,
					},
					Op: ">=",
				},
			},
			err: nil,
		},
		{
			query: `
			select * from table1 where aCol>=-5;
			`,
			exp: &lyx.Select{

				TargetList: []lyx.Node{&lyx.AExprEmpty{}},
				FromClause: []lyx.FromClauseNode{&lyx.RangeVar{
					RelationName: "table1",
				},
				},
				Where: &lyx.AExprOp{
					Left: &lyx.ColumnRef{
						ColName:    "aCol",
						TableAlias: "",
					},
					Right: &lyx.AExprIConst{
						Value: -5,
					},
					Op: ">=",
				},
			},
			err: nil,
		},
		{
			query: `
			select * from table1 where aCol<=5;
			`,
			exp: &lyx.Select{

				TargetList: []lyx.Node{&lyx.AExprEmpty{}},
				FromClause: []lyx.FromClauseNode{&lyx.RangeVar{
					RelationName: "table1",
				},
				},
				Where: &lyx.AExprOp{
					Left: &lyx.ColumnRef{
						ColName:    "aCol",
						TableAlias: "",
					},
					Right: &lyx.AExprIConst{
						Value: 5,
					},
					Op: "<=",
				},
			},
			err: nil,
		},

		/* XXX: todo: make negate operator */
		{
			query: `
			select * from table1 where aCol=-922337203685477588;
			`,
			exp: &lyx.Select{

				TargetList: []lyx.Node{&lyx.AExprEmpty{}},
				FromClause: []lyx.FromClauseNode{&lyx.RangeVar{
					RelationName: "table1",
				},
				},
				Where: &lyx.AExprOp{
					Left: &lyx.ColumnRef{
						ColName:    "aCol",
						TableAlias: "",
					},
					Right: &lyx.AExprIConst{
						Value: -922337203685477588,
					},
					Op: "=",
				},
			},
			err: nil,
		},
	} {
		tmp, _, err := lyx.Parse(tt.query)

		if tt.err == nil {
			assert.NoError(err, "query %s", tt.query)
			assert.Equal(tt.exp, tmp[0], tt.query)
		} else {
			assert.Error(err, "query %s", tt.query)
		}

	}
}

func TestSelect(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query string
		exp   lyx.Node
		err   error
	}

	for _, tt := range []tcase{
		{
			query: `SELECT 
			c.a.id, 
			c.a.uuid
		   FROM c.a 
		   WHERE c.a.title ILIKE '%zvo%' 
		   ORDER BY c.a.id DESC 
		   LIMIT 5 OFFSET 0`,
			exp: &lyx.Select{
				Limit: &lyx.SelectLimit{
					CountLoc:  115,
					OffsetLoc: 123,
					LimitOffset: &lyx.AExprIConst{
						Value: 0,
					},
					LimitCount: &lyx.AExprIConst{
						Value: 5,
					},
				},
				FromClause: []lyx.FromClauseNode{
					&lyx.RangeVar{
						SchemaName:   "c",
						RelationName: "a",
					},
				},
				Where: &lyx.AExprOp{
					Left: &lyx.ColumnRef{
						TableAlias: "a",
						ColName:    "title",
					},
					Right: &lyx.AExprSConst{
						Value: "%zvo%",
					},
					Op: "ILIKE",
				},
				TargetList: []lyx.Node{
					&lyx.ColumnRef{
						TableAlias: "a",
						ColName:    "id",
					},
					&lyx.ColumnRef{
						TableAlias: "a",
						ColName:    "uuid",
					},
				},
				SortClause: []lyx.Node{
					&lyx.SortBy{
						Node: &lyx.ColumnRef{
							TableAlias: "a",
							ColName:    "id",
						},
						SortbyDir: lyx.SORTBY_DESC,
					},
				},
			},
		},
		{
			query: `SELECT rid FROM sh1.t1 WHERE sh1.t1.col1 = '1122'`,
			exp: &lyx.Select{
				FromClause: []lyx.FromClauseNode{
					&lyx.RangeVar{
						SchemaName:   "sh1",
						RelationName: "t1",
					},
				},
				Where: &lyx.AExprOp{
					Left: &lyx.ColumnRef{
						TableAlias: "t1",
						ColName:    "col1",
					},
					Right: &lyx.AExprSConst{
						Value: "1122",
					},
					Op: "=",
				},
				TargetList: []lyx.Node{
					&lyx.ColumnRef{
						ColName: "rid",
					},
				},
			},
			err: nil,
		},

		{
			query: `SELECT rid FROM shds WHERE sds = '1122' FOR SHARE`,
			exp: &lyx.Select{
				LockingClause: []lyx.Node{&lyx.LockingClause{Strength: lyx.LCS_FORSHARE}},
				FromClause: []lyx.FromClauseNode{
					&lyx.RangeVar{
						RelationName: "shds",
					},
				},
				Where: &lyx.AExprOp{
					Left: &lyx.ColumnRef{
						ColName: "sds",
					},
					Right: &lyx.AExprSConst{
						Value: "1122",
					},
					Op: "=",
				},
				TargetList: []lyx.Node{
					&lyx.ColumnRef{
						ColName: "rid",
					},
				},
			},
			err: nil,
		},
		{
			query: "select 42",
			exp: &lyx.Select{
				TargetList: []lyx.Node{&lyx.AExprIConst{Value: 42}},
				Where:      &lyx.AExprEmpty{},
			},
			err: nil,
		},
		{
			query: "select * from xx where i = 1 ",
			exp: &lyx.Select{

				TargetList: []lyx.Node{&lyx.AExprEmpty{}},
				FromClause: []lyx.FromClauseNode{&lyx.RangeVar{
					RelationName: "xx",
				},
				},
				Where: &lyx.AExprOp{
					Left: &lyx.ColumnRef{
						ColName:    "i",
						TableAlias: "",
					},
					Right: &lyx.AExprIConst{
						Value: 1,
					},
					Op: "=",
				},
			},
			err: nil,
		},

		{
			query: "select * from xx where i = 1 order by i ",
			exp: &lyx.Select{
				TargetList: []lyx.Node{&lyx.AExprEmpty{}},
				FromClause: []lyx.FromClauseNode{
					&lyx.RangeVar{
						RelationName: "xx",
					},
				},
				Where: &lyx.AExprOp{
					Left: &lyx.ColumnRef{
						ColName:    "i",
						TableAlias: "",
					},
					Right: &lyx.AExprIConst{
						Value: 1,
					},
					Op: "=",
				},
				SortClause: []lyx.Node{
					&lyx.SortBy{
						Node: &lyx.ColumnRef{
							ColName: "i",
						},
						SortbyDir: lyx.SORTBY_DEFAULT,
					},
				},
			},
			err: nil,
		},

		{
			query: "select * from xx where i = 1 limit 7 ",
			exp: &lyx.Select{
				Limit: &lyx.SelectLimit{
					OffsetLoc: lyx.ParseLocUnknown,
					CountLoc:  29,
					LimitCount: &lyx.AExprIConst{
						Value: 7,
					},
				},
				TargetList: []lyx.Node{&lyx.AExprEmpty{}},
				FromClause: []lyx.FromClauseNode{&lyx.RangeVar{
					RelationName: "xx",
				},
				},
				Where: &lyx.AExprOp{
					Left: &lyx.ColumnRef{
						ColName:    "i",
						TableAlias: "",
					},
					Right: &lyx.AExprIConst{
						Value: 1,
					},
					Op: "=",
				},
			},
			err: nil,
		},

		{
			query: "select * from xx where i = 1 group by i ",
			exp: &lyx.Select{
				TargetList: []lyx.Node{&lyx.AExprEmpty{}},
				FromClause: []lyx.FromClauseNode{&lyx.RangeVar{
					RelationName: "xx",
				},
				},
				Where: &lyx.AExprOp{
					Left: &lyx.ColumnRef{
						ColName:    "i",
						TableAlias: "",
					},
					Right: &lyx.AExprIConst{
						Value: 1,
					},
					Op: "=",
				},
				GroupBy: &lyx.GroupBy{
					GroupByList: []lyx.Node{
						&lyx.ColumnRef{
							ColName: "i",
						},
					},
				},
			},
			err: nil,
		},

		{
			query: "select * from xx where i = 1 group by i having sum(i)",
			exp: &lyx.Select{
				TargetList: []lyx.Node{&lyx.AExprEmpty{}},
				FromClause: []lyx.FromClauseNode{&lyx.RangeVar{
					RelationName: "xx",
				},
				},
				Where: &lyx.AExprOp{
					Left: &lyx.ColumnRef{
						ColName:    "i",
						TableAlias: "",
					},
					Right: &lyx.AExprIConst{
						Value: 1,
					},
					Op: "=",
				},
				GroupBy: &lyx.GroupBy{
					GroupByList: []lyx.Node{
						&lyx.ColumnRef{
							ColName: "i",
						},
					},
				},
			},
			err: nil,
		},

		{
			query: "select * from xx where i = 1 order by i limit 7 ",
			exp: &lyx.Select{
				Limit: &lyx.SelectLimit{
					OffsetLoc: lyx.ParseLocUnknown,
					CountLoc:  40,
					LimitCount: &lyx.AExprIConst{
						Value: 7,
					},
				},
				TargetList: []lyx.Node{&lyx.AExprEmpty{}},
				FromClause: []lyx.FromClauseNode{
					&lyx.RangeVar{
						RelationName: "xx",
					},
				},
				Where: &lyx.AExprOp{
					Left: &lyx.ColumnRef{
						ColName:    "i",
						TableAlias: "",
					},
					Right: &lyx.AExprIConst{
						Value: 1,
					},
					Op: "=",
				},
				SortClause: []lyx.Node{
					&lyx.SortBy{
						Node: &lyx.ColumnRef{
							ColName: "i",
						},
						SortbyDir: lyx.SORTBY_DEFAULT,
					},
				},
			},
			err: nil,
		},
		{
			query: "select * from xx where i = 1 AND j = 2 ",
			exp: &lyx.Select{
				TargetList: []lyx.Node{&lyx.AExprEmpty{}},
				FromClause: []lyx.FromClauseNode{&lyx.RangeVar{
					RelationName: "xx",
				},
				},
				Where: &lyx.AExprOp{
					Op: "AND",
					Left: &lyx.AExprOp{
						Left: &lyx.ColumnRef{
							ColName:    "i",
							TableAlias: "",
						},
						Right: &lyx.AExprIConst{
							Value: 1,
						},
						Op: "=",
					},
					Right: &lyx.AExprOp{
						Left: &lyx.ColumnRef{
							ColName:    "j",
							TableAlias: "",
						},
						Right: &lyx.AExprIConst{
							Value: 2,
						},
						Op: "=",
					},
				},
			},
			err: nil,
		},
		{
			query: `
			select id from tbl where i = 12 for update skip locked limit 1
			`,
			exp: &lyx.Select{
				LockingClause: []lyx.Node{&lyx.LockingClause{Strength: lyx.LCS_FORUPDATE, WaitPolicy: lyx.LockWaitSkip}},
				Limit: &lyx.SelectLimit{
					OffsetLoc: lyx.ParseLocUnknown,
					CountLoc:  59,
					LimitCount: &lyx.AExprIConst{
						Value: 1,
					},
				},
				FromClause: []lyx.FromClauseNode{
					&lyx.RangeVar{
						RelationName: "tbl",
					},
				},
				Where: &lyx.AExprOp{
					Left:  &lyx.ColumnRef{ColName: "i"},
					Right: &lyx.AExprIConst{Value: 12},
					Op:    "=",
				},
				TargetList: []lyx.Node{&lyx.ColumnRef{ColName: "id"}},
			},
			err: nil,
		},
		{
			query: `
			select id from tbl where i = 12 for update skip locked limit 1 offset 0
			`,
			exp: &lyx.Select{
				LockingClause: []lyx.Node{&lyx.LockingClause{Strength: lyx.LCS_FORUPDATE, WaitPolicy: lyx.LockWaitSkip}},
				Limit: &lyx.SelectLimit{
					CountLoc:  59,
					OffsetLoc: 67,
					LimitOffset: &lyx.AExprIConst{
						Value: 0,
					},
					LimitCount: &lyx.AExprIConst{
						Value: 1,
					},
				},
				FromClause: []lyx.FromClauseNode{
					&lyx.RangeVar{
						RelationName: "tbl",
					},
				},
				Where: &lyx.AExprOp{
					Left:  &lyx.ColumnRef{ColName: "i"},
					Right: &lyx.AExprIConst{Value: 12},
					Op:    "=",
				},
				TargetList: []lyx.Node{&lyx.ColumnRef{ColName: "id"}},
			},
			err: nil,
		},

		{
			query: `SELECT * FROM (SELECT * FROM tt)`,
			exp: &lyx.Select{
				FromClause: []lyx.FromClauseNode{
					&lyx.SubSelect{
						Arg: &lyx.Select{
							FromClause: []lyx.FromClauseNode{
								&lyx.RangeVar{
									RelationName: "tt",
								},
							},

							Where:      &lyx.AExprEmpty{},
							TargetList: []lyx.Node{&lyx.AExprEmpty{}},
						},
					},
				},
				Where:      &lyx.AExprEmpty{},
				TargetList: []lyx.Node{&lyx.AExprEmpty{}},
			},
			err: nil,
		},
		{
			query: `SELECT * FROM t TABLESAMPLE SYSTEM (1.0)`,
			exp: &lyx.Select{
				FromClause: []lyx.FromClauseNode{
					&lyx.RangeVar{
						RelationName: "t",
					},
				},
				Where:      &lyx.AExprEmpty{},
				TargetList: []lyx.Node{&lyx.AExprEmpty{}},
			},
			err: nil,
		},
		{
			query: `SELECT * FROM t TABLESAMPLE SYSTEM (1.0) REPEATABLE (1)`,
			exp: &lyx.Select{
				FromClause: []lyx.FromClauseNode{
					&lyx.RangeVar{
						RelationName: "t",
					},
				},
				Where:      &lyx.AExprEmpty{},
				TargetList: []lyx.Node{&lyx.AExprEmpty{}},
			},
			err: nil,
		},
	} {
		tmp, _, err := lyx.Parse(tt.query)

		assert.NoError(err, tt.query)

		assert.Equal(tt.exp, tmp[0], tt.query)
	}
}

func TestSetOp(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query string
		exp   lyx.Node
		err   error
	}

	for _, tt := range []tcase{
		{
			query: `SELECT 1 UNION SELECT 2`,
			exp: &lyx.Select{
				Op: lyx.SetOpUnion,
				LArg: &lyx.Select{
					TargetList: []lyx.Node{
						&lyx.AExprIConst{Value: 1},
					},
					Where: &lyx.AExprEmpty{},
				},
				RArg: &lyx.Select{
					TargetList: []lyx.Node{
						&lyx.AExprIConst{Value: 2},
					},
					Where: &lyx.AExprEmpty{},
				},
			},
			err: nil,
		},
		{
			query: `SELECT 1 INTERSECT SELECT 2`,
			exp: &lyx.Select{
				Op: lyx.SetOpIntersect,
				LArg: &lyx.Select{
					TargetList: []lyx.Node{
						&lyx.AExprIConst{Value: 1},
					},
					Where: &lyx.AExprEmpty{},
				},
				RArg: &lyx.Select{
					TargetList: []lyx.Node{
						&lyx.AExprIConst{Value: 2},
					},
					Where: &lyx.AExprEmpty{},
				},
			},
			err: nil,
		},
		{
			query: `SELECT 1 EXCEPT SELECT 2`,
			exp: &lyx.Select{
				Op: lyx.SetOpExcept,
				LArg: &lyx.Select{
					TargetList: []lyx.Node{
						&lyx.AExprIConst{Value: 1},
					},
					Where: &lyx.AExprEmpty{},
				},
				RArg: &lyx.Select{
					TargetList: []lyx.Node{
						&lyx.AExprIConst{Value: 2},
					},
					Where: &lyx.AExprEmpty{},
				},
			},
			err: nil,
		},
		{
			query: `SELECT * FROM a WHERE i = 1 UNION SELECT * FROM b WHERE j = 1`,
			exp: &lyx.Select{
				Op: lyx.SetOpUnion,
				LArg: &lyx.Select{
					TargetList: []lyx.Node{
						&lyx.AExprEmpty{},
					},
					Where: &lyx.AExprOp{
						Left: &lyx.ColumnRef{
							ColName: "i",
						},
						Right: &lyx.AExprIConst{Value: 1},
						Op:    "=",
					},
					FromClause: []lyx.FromClauseNode{
						&lyx.RangeVar{
							RelationName: "a",
						},
					},
				},
				RArg: &lyx.Select{
					TargetList: []lyx.Node{
						&lyx.AExprEmpty{},
					},
					Where: &lyx.AExprOp{
						Left: &lyx.ColumnRef{
							ColName: "j",
						},
						Right: &lyx.AExprIConst{Value: 1},
						Op:    "=",
					},
					FromClause: []lyx.FromClauseNode{
						&lyx.RangeVar{
							RelationName: "b",
						},
					},
				},
			},
			err: nil,
		},

		{
			query: `SELECT * FROM a WHERE i = 1 UNION ALL SELECT * FROM b WHERE j = 1`,
			exp: &lyx.Select{
				Op: lyx.SetOpUnion,
				LArg: &lyx.Select{
					TargetList: []lyx.Node{
						&lyx.AExprEmpty{},
					},
					Where: &lyx.AExprOp{
						Left: &lyx.ColumnRef{
							ColName: "i",
						},
						Right: &lyx.AExprIConst{Value: 1},
						Op:    "=",
					},
					FromClause: []lyx.FromClauseNode{
						&lyx.RangeVar{
							RelationName: "a",
						},
					},
				},
				RArg: &lyx.Select{
					TargetList: []lyx.Node{
						&lyx.AExprEmpty{},
					},
					Where: &lyx.AExprOp{
						Left: &lyx.ColumnRef{
							ColName: "j",
						},
						Right: &lyx.AExprIConst{Value: 1},
						Op:    "=",
					},
					FromClause: []lyx.FromClauseNode{
						&lyx.RangeVar{
							RelationName: "b",
						},
					},
				},
			},
			err: nil,
		},
	} {
		tmp, _, err := lyx.Parse(tt.query)

		assert.NoError(err, tt.query)

		assert.Equal(tt.exp, tmp[0], tt.query)
	}
}

func TestSelectMultipleRelations(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query string
		exp   lyx.Node
		err   error
	}

	for _, tt := range []tcase{
		{
			query: "select * from xx, xx2 ",
			exp: &lyx.Select{
				TargetList: []lyx.Node{&lyx.AExprEmpty{}},
				FromClause: []lyx.FromClauseNode{&lyx.RangeVar{
					RelationName: "xx",
				},
					&lyx.RangeVar{
						RelationName: "xx2",
					},
				},
				Where: &lyx.AExprEmpty{},
			},
			err: nil,
		},

		{
			query: "select * from xx, xx2 b where b.i = 1",
			exp: &lyx.Select{
				TargetList: []lyx.Node{&lyx.AExprEmpty{}},
				FromClause: []lyx.FromClauseNode{&lyx.RangeVar{
					RelationName: "xx",
				},
					&lyx.RangeVar{
						RelationName: "xx2",
						Alias:        "b",
					},
				},
				Where: &lyx.AExprOp{
					Left: &lyx.ColumnRef{
						ColName:    "i",
						TableAlias: "b",
					},
					Right: &lyx.AExprIConst{Value: 1},
					Op:    "=",
				},
			},
			err: nil,
		},
	} {
		tmp, _, err := lyx.Parse(tt.query)

		assert.NoError(err)

		assert.Equal(tt.exp, tmp[0], tt.query)
	}
}

func TestSelectBetween(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query string
		exp   lyx.Node
		err   error
	}

	for _, tt := range []tcase{
		{
			query: "SELECT * FROM xxmixed WHERE id BETWEEN 21 AND 22 ORDER BY id;",
			exp: &lyx.Select{
				TargetList: []lyx.Node{&lyx.AExprEmpty{}},
				FromClause: []lyx.FromClauseNode{&lyx.RangeVar{
					RelationName: "xxmixed",
				},
				},
				Where: &lyx.AExprOp{
					Left: &lyx.ColumnRef{
						ColName: "id",
					},
					Right: &lyx.AExprList{
						List: []lyx.Node{
							&lyx.AExprIConst{
								Value: 21,
							},
							&lyx.AExprIConst{
								Value: 22,
							},
						},
					},
					Op: "BETWEEN",
				},

				SortClause: []lyx.Node{
					&lyx.SortBy{
						Node: &lyx.ColumnRef{
							ColName: "id",
						},
						SortbyDir: lyx.SORTBY_DEFAULT,
					},
				},
			},
			err: nil,
		},
	} {
		tmp, _, err := lyx.Parse(tt.query)

		assert.NoError(err, "query %s", tt.query)

		assert.Equal(tt.exp, tmp[0], "query %s", tt.query)
	}
}

func TestSelectAlias(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query string
		exp   lyx.Node
		err   error
	}

	for _, tt := range []tcase{

		{
			query: "SELECT kind, sum(len) AS total FROM films GROUP BY kind;",
			exp: &lyx.Select{
				TargetList: []lyx.Node{&lyx.ColumnRef{ColName: "kind"},
					&lyx.ResTarget{
						Name: "total",
						Value: &lyx.FuncApplication{
							Name: "sum",
							Args: []lyx.Node{
								&lyx.ColumnRef{
									ColName: "len",
								},
							},
						},
					},
				},
				FromClause: []lyx.FromClauseNode{&lyx.RangeVar{
					RelationName: "films",
				},
				},
				Where: &lyx.AExprEmpty{},
				GroupBy: &lyx.GroupBy{
					GroupByList: []lyx.Node{
						&lyx.ColumnRef{ColName: "kind"},
					},
				},
			},
			err: nil,
		},

		{
			query: "SELECT kind, sum(len) AS total FROM films AS f GROUP BY kind;",
			exp: &lyx.Select{
				TargetList: []lyx.Node{&lyx.ColumnRef{ColName: "kind"},
					&lyx.ResTarget{
						Name: "total",
						Value: &lyx.FuncApplication{
							Name: "sum",
							Args: []lyx.Node{
								&lyx.ColumnRef{
									ColName: "len",
								},
							},
						},
					},
				},
				FromClause: []lyx.FromClauseNode{&lyx.RangeVar{
					RelationName: "films",
					Alias:        "f",
				},
				},
				Where: &lyx.AExprEmpty{},
				GroupBy: &lyx.GroupBy{
					GroupByList: []lyx.Node{
						&lyx.ColumnRef{ColName: "kind"},
					},
				},
			},
			err: nil,
		},
	} {
		tmp, _, err := lyx.Parse(tt.query)

		assert.NoError(err, "query %s", tt.query)

		assert.Equal(tt.exp, tmp[0], tt.query)
	}
}

func TestCreate(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query string
		exp   lyx.Node
		err   error
	}

	for _, tt := range []tcase{
		{
			query: `create table "xx-x" ( i int )`,
			exp: &lyx.CreateTable{
				TableRv: &lyx.RangeVar{
					RelationName: "xx-x",
				},
				TableElts: []lyx.Node{
					&lyx.TableElt{
						ColName: "i",
						ColType: "int",
					},
				},
			},
			err: nil,
		},
		{
			query: "create table xx ( i int )",
			exp: &lyx.CreateTable{
				TableRv: &lyx.RangeVar{
					RelationName: "xx",
				},
				TableElts: []lyx.Node{
					&lyx.TableElt{
						ColName: "i",
						ColType: "int",
					},
				},
			},
			err: nil,
		},

		{
			query: "create table sh1.xx ( i int )",
			exp: &lyx.CreateTable{
				TableRv: &lyx.RangeVar{
					SchemaName:   "sh1",
					RelationName: "xx",
				},
				TableElts: []lyx.Node{
					&lyx.TableElt{
						ColName: "i",
						ColType: "int",
					},
				},
			},
			err: nil,
		},
		{
			query: "create table sh1.'xx' ( i int )",
			exp: &lyx.CreateTable{
				TableRv: &lyx.RangeVar{
					SchemaName:   "sh1",
					RelationName: "xx",
				},
				TableElts: []lyx.Node{
					&lyx.TableElt{
						ColName: "i",
						ColType: "int",
					},
				},
			},
			err: nil,
		},

		/* same test, no spaces between tokens */
		{
			query: "create table xx(i int)",
			exp: &lyx.CreateTable{
				TableRv: &lyx.RangeVar{
					RelationName: "xx",
				},
				TableElts: []lyx.Node{
					&lyx.TableElt{
						ColName: "i",
						ColType: "int",
					},
				},
			},
			err: nil,
		},

		/* PRIMARY KEY feature */
		{
			query: "create table xx(i int primary key)",
			exp: &lyx.CreateTable{
				TableRv: &lyx.RangeVar{
					RelationName: "xx",
				},
				TableElts: []lyx.Node{
					&lyx.TableElt{
						ColName: "i",
						ColType: "int",
					},
				},
			},
			err: nil,
		},

		/* FOREIGN KEY feature */
		{
			query: "create table ott (i int REFERENCES  tt(i))",
			exp: &lyx.CreateTable{
				TableRv: &lyx.RangeVar{
					RelationName: "ott",
				},
				TableElts: []lyx.Node{
					&lyx.TableElt{
						ColName: "i",
						ColType: "int",
					},
				},
			},
			err: nil,
		},

		/* same test, no spaces between tokens */
		{
			query: "create table tt(i int);",
			exp: &lyx.CreateTable{
				TableRv: &lyx.RangeVar{
					RelationName: "tt",
				},
				TableElts: []lyx.Node{
					&lyx.TableElt{
						ColName: "i",
						ColType: "int",
					},
				},
			},
			err: nil,
		},

		{
			query: "CREATE TABLE sshjt1(i int, j int);",
			exp: &lyx.CreateTable{
				TableRv: &lyx.RangeVar{
					RelationName: "sshjt1",
				},
				TableElts: []lyx.Node{
					&lyx.TableElt{
						ColName: "i",
						ColType: "int",
					},
					&lyx.TableElt{
						ColName: "j",
						ColType: "int",
					},
				},
			},
			err: nil,
		},

		{
			query: "CREATE TABLE orders(id INT PRIMARY KEY);",
			exp: &lyx.CreateTable{
				TableRv: &lyx.RangeVar{
					RelationName: "orders",
				},
				TableElts: []lyx.Node{
					&lyx.TableElt{
						ColName: "id",
						ColType: "INT",
					},
				},
			},
			err: nil,
		},

		{
			query: "CREATE TABLE delivery(id INT PRIMARY KEY, order_id INT, FOREIGN KEY(order_id) REFERENCES orders(id));",
			exp: &lyx.CreateTable{
				TableRv: &lyx.RangeVar{
					RelationName: "delivery",
				},
				TableElts: []lyx.Node{
					&lyx.TableElt{
						ColName: "id",
						ColType: "INT",
					}, &lyx.TableElt{
						ColName: "order_id",
						ColType: "INT",
					}, nil,
				},
			},
			err: nil,
		},

		{
			query: `create table tt(i int, j int check(j != 11));`,
			exp: &lyx.CreateTable{
				TableRv: &lyx.RangeVar{
					RelationName: "tt",
				},
				TableElts: []lyx.Node{
					&lyx.TableElt{
						ColName: "i",
						ColType: "int",
					},
					&lyx.TableElt{
						ColName: "j",
						ColType: "int",
					},
				},
			},
			err: nil,
		},

		{
			query: "create database reg",
			exp:   &lyx.CreateDatabase{},
			err:   nil,
		},

		{
			query: "create role reg",
			exp:   &lyx.CreateRole{},
			err:   nil,
		},
		{
			query: `create  index on ui  using btree(c1);`,
			exp:   &lyx.CreateIndex{},
			err:   nil,
		},
		{
			query: `create unique index on ui  using btree(c1);`,
			exp:   &lyx.CreateIndex{},
			err:   nil,
		},
		{
			query: `CREATE UNIQUE INDEX CONCURRENTLY IF NOT EXISTS IDX ON DB_TABLE_NAME (uid) /* __spqr__allow_multishard: true */;`,
			exp:   &lyx.CreateIndex{},
			err:   nil,
		},
	} {
		tmp, _, err := lyx.Parse(tt.query)

		assert.NoError(err, "query %s", tt.query)

		assert.Equal(tt.exp, tmp[0], tt.query)
	}
}

func TestCreateSchema(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query string
		exp   lyx.Node
		err   error
	}
	for _, tt := range []tcase{
		{
			query: "create schema sh1",
			exp:   &lyx.CreateSchema{},
			err:   nil,
		},
	} {
		tmp, _, err := lyx.Parse(tt.query)

		assert.NoError(err, "query %s", tt.query)

		assert.Equal(tt.exp, tmp[0], tt.query)
	}
}

func TestCreateEnum(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query string
		exp   lyx.Node
		err   error
	}
	for _, tt := range []tcase{
		{
			query: "CREATE TYPE status AS ENUM ('new', 'in_progress', 'done', 'archived');",
			exp:   &lyx.DefineStmt{},
			err:   nil,
		},
	} {
		tmp, _, err := lyx.Parse(tt.query)

		assert.NoError(err, "query %s", tt.query)

		assert.Equal(tt.exp, tmp[0], tt.query)
	}
}

func TestCreateExtension(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query string
		exp   lyx.Node
		err   error
	}
	for _, tt := range []tcase{
		{
			query: "create extension e1",
			exp: &lyx.CreateExtension{
				Extname: "e1",
			},
			err: nil,
		},
	} {
		tmp, _, err := lyx.Parse(tt.query)

		assert.NoError(err, "query %s", tt.query)

		assert.Equal(tt.exp, tmp[0], tt.query)
	}
}

func TestInsert(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query string
		exp   lyx.Node
		err   error
	}

	for _, tt := range []tcase{
		{
			query: "insert into xx default values",
			exp: &lyx.Insert{
				TableRef: &lyx.RangeVar{
					RelationName: "xx",
					SchemaName:   "",
					Alias:        "",
				},
				Columns:   nil,
				SubSelect: nil,
			},
			err: nil,
		},
		{
			query: `INSERT INTO test_table (id, test_field) values (560, 5622159703929188019)`,
			exp: &lyx.Insert{
				TableRef: &lyx.RangeVar{
					RelationName: "test_table",
					SchemaName:   "",
					Alias:        "",
				},
				Columns: []string{"id", "test_field"},
				SubSelect: &lyx.ValueClause{
					ValuesLoc: 40,
					RowLocs:   [][2]lyx.ParseLoc{{47, 73}},
					Values: [][]lyx.Node{
						{
							&lyx.AExprIConst{Value: 560},
							&lyx.AExprIConst{Value: 5622159703929188019},
						},
					},
				},
			},
			err: nil,
		},
		{
			query: "insert into xx (id) values(1)",
			exp: &lyx.Insert{
				TableRef: &lyx.RangeVar{
					RelationName: "xx",
					SchemaName:   "",
					Alias:        "",
				},
				Columns: []string{"id"},
				SubSelect: &lyx.ValueClause{
					ValuesLoc: 20,
					RowLocs:   [][2]lyx.ParseLoc{{26, 29}},
					Values: [][]lyx.Node{
						{
							&lyx.AExprIConst{Value: 1},
						},
					},
				},
			},
			err: nil,
		},

		{
			query: "INSERT INTO xx (w_id) SELECT 20;",
			exp: &lyx.Insert{
				TableRef: &lyx.RangeVar{
					RelationName: "xx",
					SchemaName:   "",
					Alias:        "",
				},
				Columns: []string{"w_id"},
				SubSelect: &lyx.Select{
					TargetList: []lyx.Node{&lyx.AExprIConst{Value: 20}},
					Where:      &lyx.AExprEmpty{},
				},
			},
			err: nil,
		},

		{
			query: "Insert into xx (i) select * from yy where i = 8",
			exp: &lyx.Insert{
				TableRef: &lyx.RangeVar{
					RelationName: "xx",
					SchemaName:   "",
					Alias:        "",
				},
				Columns: []string{"i"},
				SubSelect: &lyx.Select{
					TargetList: []lyx.Node{&lyx.AExprEmpty{}},
					FromClause: []lyx.FromClauseNode{
						&lyx.RangeVar{
							RelationName: "yy",
						},
					},
					Where: &lyx.AExprOp{
						Left: &lyx.ColumnRef{
							ColName: "i",
						},
						Right: &lyx.AExprIConst{Value: 8},
						Op:    "=",
					},
				},
			},
			err: nil,
		},

		{
			query: `INSERT INTO films (code, title, did, date_prod, kind)
			VALUES ('T_601', 'Yojimbo', 106, '1961-06-16', 'Drama');`,
			exp: &lyx.Insert{
				TableRef: &lyx.RangeVar{
					RelationName: "films",
					SchemaName:   "",
					Alias:        "",
				},
				Columns: []string{"code", "title", "did", "date_prod", "kind"},
				SubSelect: &lyx.ValueClause{
					ValuesLoc: 57,
					RowLocs:   [][2]lyx.ParseLoc{{64, 112}},
					Values: [][]lyx.Node{
						{
							&lyx.AExprSConst{Value: "T_601"},
							&lyx.AExprSConst{Value: "Yojimbo"},
							&lyx.AExprIConst{Value: 106},
							&lyx.AExprSConst{Value: "1961-06-16"},
							&lyx.AExprSConst{Value: "Drama"},
						},
					},
				},
			},
			err: nil,
		},

		///

		{
			query: `INSERT INTO films SELECT * FROM tmp_films WHERE date_prod < '2004-05-07';`,
			exp: &lyx.Insert{
				TableRef: &lyx.RangeVar{
					RelationName: "films",
					SchemaName:   "",
					Alias:        "",
				},
				SubSelect: &lyx.Select{
					TargetList: []lyx.Node{&lyx.AExprEmpty{}},
					FromClause: []lyx.FromClauseNode{&lyx.RangeVar{
						RelationName: "tmp_films",
					},
					},
					Where: &lyx.AExprOp{
						Left: &lyx.ColumnRef{
							ColName:    "date_prod",
							TableAlias: "",
						},
						Right: &lyx.AExprSConst{
							Value: "2004-05-07",
						},
						Op: "<",
					},
				},
			},
			err: nil,
		},

		{
			query: "insert into xx (id,id2) values(1,2)",
			exp: &lyx.Insert{
				TableRef: &lyx.RangeVar{
					RelationName: "xx",
					SchemaName:   "",
					Alias:        "",
				},
				Columns: []string{
					"id",
					"id2",
				},
				SubSelect: &lyx.ValueClause{
					ValuesLoc: 24,
					RowLocs:   [][2]lyx.ParseLoc{{30, 35}},
					Values: [][]lyx.Node{
						{
							&lyx.AExprIConst{Value: 1},
							&lyx.AExprIConst{Value: 2},
						},
					},
				},
			},
			err: nil,
		},
		{
			query: "INSERT INTO xxtt1 (j, i, w_id) VALUES(2121221, -211212, 21);",
			exp: &lyx.Insert{
				TableRef: &lyx.RangeVar{
					RelationName: "xxtt1",
					SchemaName:   "",
					Alias:        "",
				},
				Columns: []string{"j", "i", "w_id"},
				SubSelect: &lyx.ValueClause{
					ValuesLoc: 31,
					RowLocs:   [][2]lyx.ParseLoc{{37, 59}},
					Values: [][]lyx.Node{
						{
							&lyx.AExprIConst{Value: 2121221},
							&lyx.AExprIConst{Value: -211212},
							&lyx.AExprIConst{Value: 21},
						},
					},
				},
			},
			err: nil,
		},

		/* only first tuple from values clause parsed  */
		{
			query: "insert into xx (id,id2) values(1,2), (2,3), ( 4, 5)",
			exp: &lyx.Insert{
				TableRef: &lyx.RangeVar{
					RelationName: "xx",
					SchemaName:   "",
					Alias:        "",
				},
				Columns: []string{
					"id",
					"id2",
				},
				SubSelect: &lyx.ValueClause{
					ValuesLoc: 24,
					RowLocs:   [][2]lyx.ParseLoc{{30, 35}, {37, 42}, {44, 51}},
					Values: [][]lyx.Node{
						{
							&lyx.AExprIConst{Value: 1},
							&lyx.AExprIConst{Value: 2},
						},
						{
							&lyx.AExprIConst{Value: 2},
							&lyx.AExprIConst{Value: 3},
						},
						{
							&lyx.AExprIConst{Value: 4},
							&lyx.AExprIConst{Value: 5},
						},
					},
				},
			},
			err: nil,
		},

		/* insert from select */
		{
			query: "insert into xx select * from xx2 where id2 = 7",
			exp: &lyx.Insert{
				TableRef: &lyx.RangeVar{
					RelationName: "xx",
					SchemaName:   "",
					Alias:        "",
				},
				SubSelect: &lyx.Select{
					TargetList: []lyx.Node{&lyx.AExprEmpty{}},
					FromClause: []lyx.FromClauseNode{&lyx.RangeVar{
						RelationName: "xx2",
					},
					},
					Where: &lyx.AExprOp{
						Left: &lyx.ColumnRef{
							TableAlias: "",
							ColName:    "id2",
						},
						Right: &lyx.AExprIConst{
							Value: 7,
						},
						Op: "=",
					},
				},
			},
			err: nil,
		},

		/* Explicit row */
		{
			query: `
			INSERT INTO lol.kek
(
 id,
 info
 )
VALUES(2822, ROW('none', '0'));
`,
			exp: &lyx.Insert{
				TableRef: &lyx.RangeVar{
					RelationName: "kek",
					SchemaName:   "lol",
					Alias:        "",
				},

				Columns: []string{"id", "info"},
				SubSelect: &lyx.ValueClause{
					ValuesLoc: 40,
					RowLocs:   [][2]lyx.ParseLoc{{46, 70}},
					Values: [][]lyx.Node{
						{
							&lyx.AExprIConst{
								Value: 2822,
							},
							nil,
						},
					},
				},
			},
			err: nil,
		},
		{
			query: `
			INSERT INTO lol.kek
(
 id,
 info,
 bytes
 )
VALUES(2822, ROW('none', '0'), ''::bytea);
`,
			exp: &lyx.Insert{
				TableRef: &lyx.RangeVar{
					RelationName: "kek",
					SchemaName:   "lol",
					Alias:        "",
				},
				Columns: []string{"id", "info", "bytes"},
				SubSelect: &lyx.ValueClause{
					ValuesLoc: 48,
					RowLocs:   [][2]lyx.ParseLoc{{54, 89}},
					Values: [][]lyx.Node{
						{
							&lyx.AExprIConst{
								Value: 2822,
							},
							nil,
							&lyx.AExprSConst{
								Value: "",
							},
						},
					},
				},
			},
			err: nil,
		},
	} {
		tmp, _, err := lyx.Parse(tt.query)

		assert.NoError(err, "query %s", tt.query)

		assert.Equal(tt.exp, tmp[0], "query %s", tt.query)
	}
}

func TestInsertComplex(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query string
		exp   lyx.Node
		err   error
	}

	for _, tt := range []tcase{
		{
			query: `
			INSERT INTO
			cluster_membership(membership_partition, host_id, rpc_address, rpc_port, role, session_start, last_heartbeat, record_expiry)
			VALUES('0', '\x0d1e9794bac311ee8a19ea2e156ae3d8', '2a02:6b8:c08:6819:0:5c2f:8548:0', '6934', '2', '2024-01-24 14:15:39.699192Z', '2024-01-24 14:15:39.750655Z', '2024-01-26 14:15:39.750655Z')
			ON CONFLICT(membership_partition, host_id)
			DO UPDATE SET 
			membership_partition = '0', host_id = '\x0d1e9794bac311ee8a19ea2e156ae3d8',
			rpc_address = '2a02:6b8:c08:6819:0:5c2f:8548:0', rpc_port = '6934', role = '2', 
			session_start = '2024-01-24 14:15:39.699192Z', last_heartbeat = '2024-01-24 14:15:39.750655Z', record_expiry = '2024-01-26 14:15:39.750655Z'
			`,
			exp: &lyx.Insert{
				TableRef: &lyx.RangeVar{
					RelationName: "cluster_membership",
				},
				Columns: []string{
					"membership_partition",
					"host_id",
					"rpc_address",
					"rpc_port",
					"role",
					"session_start",
					"last_heartbeat",
					"record_expiry",
				},
				SubSelect: &lyx.ValueClause{
					ValuesLoc: 147,
					RowLocs:   [][2]lyx.ParseLoc{{153, 337}},
					Values: [][]lyx.Node{
						{
							&lyx.AExprSConst{
								Value: "0",
							},
							&lyx.AExprSConst{
								Value: "\\x0d1e9794bac311ee8a19ea2e156ae3d8",
							},
							&lyx.AExprSConst{
								Value: "2a02:6b8:c08:6819:0:5c2f:8548:0",
							},
							&lyx.AExprSConst{
								Value: "6934",
							},
							&lyx.AExprSConst{
								Value: "2",
							},
							&lyx.AExprSConst{
								Value: "2024-01-24 14:15:39.699192Z",
							},
							&lyx.AExprSConst{
								Value: "2024-01-24 14:15:39.750655Z",
							},
							&lyx.AExprSConst{
								Value: "2024-01-26 14:15:39.750655Z",
							},
						},
					},
				},

				OnConflict: &lyx.OnConflictClause{
					Action: lyx.ONCONFLICT_UPDATE,
				},
			},
			err: nil,
		},
		{
			query: `INSERT INTO "people" ("first_name","last_name","email","id") VALUES ('John','Smith','','1') RETURNING "i"`,
			err:   nil,
			exp: &lyx.Insert{
				Returning: []lyx.Node{
					&lyx.ColumnRef{
						ColName: "i",
					},
				},
				TableRef: &lyx.RangeVar{
					RelationName: "people",
				},
				Columns: []string{
					"first_name",
					"last_name",
					"email",
					"id",
				},
				SubSelect: &lyx.ValueClause{
					ValuesLoc: 61,
					RowLocs:   [][2]lyx.ParseLoc{{68, 91}},
					Values: [][]lyx.Node{
						{
							&lyx.AExprSConst{
								Value: "John",
							},
							&lyx.AExprSConst{
								Value: "Smith",
							},
							&lyx.AExprSConst{Value: ""},
							&lyx.AExprSConst{Value: "1"},
						},
					},
				},
			},
		},
		{
			query: `

INSERT
	INTO "exschema"."extable"
("cat","fox","dog","fly","bee","lol","kek","type","id","version","isok","isnotok","keys","tags","key_id",
	"key_value","value_type","state")
VALUES ('1970-01-01 12:00:00.5',111111,NULL,NULL,'9223372036854775807',
	'2','some','thing','*()*()Q*D()beiwe','0','trunk',true,'{280,fb8,909,e6,ffc}',
	'{9223372036854775806}','31337','bfuiqwefbIUGEIUWhgui..012-2-03849012381==-=-~~~?!@$#@#%%^&*^*(*)../././','0',0)

			`,
			exp: &lyx.Insert{
				TableRef: &lyx.RangeVar{
					RelationName: "extable",
					SchemaName:   "exschema",
					Alias:        "",
				},
				SubSelect: &lyx.ValueClause{
					ValuesLoc: 177,
					RowLocs:   [][2]lyx.ParseLoc{{184, 442}},
					Values: [][]lyx.Node{
						{
							&lyx.AExprSConst{Value: "1970-01-01 12:00:00.5"},
							&lyx.AExprIConst{Value: 111111},
							&lyx.AExprNConst{},
							&lyx.AExprNConst{},
							&lyx.AExprSConst{Value: "9223372036854775807"},
							&lyx.AExprSConst{Value: "2"},
							&lyx.AExprSConst{Value: "some"},
							&lyx.AExprSConst{Value: "thing"},
							&lyx.AExprSConst{Value: "*()*()Q*D()beiwe"},
							&lyx.AExprSConst{Value: "0"},
							&lyx.AExprSConst{Value: "trunk"},
							&lyx.AExprBConst{Value: true},
							&lyx.AExprSConst{Value: "{280,fb8,909,e6,ffc}"},
							&lyx.AExprSConst{Value: "{9223372036854775806}"},
							&lyx.AExprSConst{Value: "31337"},
							&lyx.AExprSConst{Value: "bfuiqwefbIUGEIUWhgui..012-2-03849012381==-=-~~~?!@$#@#%%^&*^*(*)../././"},
							&lyx.AExprSConst{Value: "0"},
							&lyx.AExprIConst{Value: 0},
						},
					},
				},
				Columns: []string{
					"cat",
					"fox",
					"dog",
					"fly",
					"bee",
					"lol",
					"kek",
					"type",
					"id",
					"version",
					"isok",
					"isnotok",
					"keys",
					"tags",
					"key_id",
					"key_value",
					"value_type",
					"state",
				},
			},
			err: nil,
		},
	} {
		tmp, _, err := lyx.Parse(tt.query)

		assert.NoError(err, "query %s", tt.query)

		assert.Equal(tt.exp, tmp[0], tt.query)
	}
}

func TestUpdate(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query string
		exp   lyx.Node
		err   error
	}

	for _, tt := range []tcase{
		/* simple update */
		{
			query: "UPDATE films SET kind = 'Dramatic' WHERE kind = 'Drama';",
			exp: &lyx.Update{
				TableRef: &lyx.RangeVar{
					RelationName: "films",
					SchemaName:   "",
					Alias:        "",
				},
				SetClause: []lyx.Node{
					&lyx.ResTarget{
						Name: "kind",
						Value: &lyx.AExprSConst{
							Value: "Dramatic",
						},
					},
				},
				Where: &lyx.AExprOp{
					Left: &lyx.ColumnRef{
						TableAlias: "",
						ColName:    "kind",
					},
					Right: &lyx.AExprSConst{Value: "Drama"},
					Op:    "=",
				},
			},
			err: nil,
		},
		{
			query: "UPDATE films as f SET kind = 'Dramatic' WHERE kind = 'Drama';",
			exp: &lyx.Update{
				TableRef: &lyx.RangeVar{
					RelationName: "films",
					SchemaName:   "",
					Alias:        "",
				},

				SetClause: []lyx.Node{
					&lyx.ResTarget{
						Name: "kind",
						Value: &lyx.AExprSConst{
							Value: "Dramatic",
						},
					},
				},
				Where: &lyx.AExprOp{
					Left: &lyx.ColumnRef{
						TableAlias: "",
						ColName:    "kind",
					},
					Right: &lyx.AExprSConst{Value: "Drama"},
					Op:    "=",
				},
			},
			err: nil,
		},

		/* another simple update */
		{
			query: `UPDATE weather SET temp_lo = temp_lo+1, temp_hi = temp_lo+15, prcp = DEFAULT
			WHERE city = 'San Francisco' AND date = '2003-07-03';`,
			exp: &lyx.Update{
				TableRef: &lyx.RangeVar{
					RelationName: "weather",
					SchemaName:   "",
					Alias:        "",
				},

				SetClause: []lyx.Node{
					&lyx.ResTarget{
						Name: "temp_lo",
						Value: &lyx.AExprOp{
							Left: &lyx.ColumnRef{
								ColName: "temp_lo",
							},
							Right: &lyx.AExprIConst{
								Value: 1,
							},
							Op: "+",
						},
					},

					&lyx.ResTarget{
						Name: "temp_hi",
						Value: &lyx.AExprOp{
							Left: &lyx.ColumnRef{
								ColName: "temp_lo",
							},
							Right: &lyx.AExprIConst{
								Value: 15,
							},
							Op: "+",
						},
					},

					&lyx.ResTarget{
						Name: "prcp",
					},
				},
				Where: &lyx.AExprOp{
					Left: &lyx.AExprOp{
						Left: &lyx.ColumnRef{
							TableAlias: "",
							ColName:    "city",
						},
						Right: &lyx.AExprSConst{
							Value: "San Francisco",
						},
						Op: "=",
					},
					Right: &lyx.AExprOp{
						Left: &lyx.ColumnRef{
							TableAlias: "",
							ColName:    "date",
						},
						Right: &lyx.AExprSConst{
							Value: "2003-07-03",
						},
						Op: "=",
					},
					Op: "AND",
				},
			},
			err: nil,
		},

		/* another simple update  with returning clause */
		{
			query: `UPDATE weather SET temp_lo = temp_lo+1, temp_hi = temp_lo+15, prcp = DEFAULT
			WHERE city = 'San Francisco' AND date = '2003-07-03'
			RETURNING temp_lo, temp_hi, prcp;`,
			exp: &lyx.Update{
				Returning: []lyx.Node{
					&lyx.ColumnRef{
						ColName: "temp_lo",
					},
					&lyx.ColumnRef{
						ColName: "temp_hi",
					},
					&lyx.ColumnRef{
						ColName: "prcp",
					},
				},
				TableRef: &lyx.RangeVar{
					RelationName: "weather",
					SchemaName:   "",
					Alias:        "",
				},
				SetClause: []lyx.Node{
					&lyx.ResTarget{
						Name: "temp_lo",
						Value: &lyx.AExprOp{
							Left: &lyx.ColumnRef{
								ColName: "temp_lo",
							},
							Right: &lyx.AExprIConst{
								Value: 1,
							},
							Op: "+",
						},
					},

					&lyx.ResTarget{
						Name: "temp_hi",
						Value: &lyx.AExprOp{
							Left: &lyx.ColumnRef{
								ColName: "temp_lo",
							},
							Right: &lyx.AExprIConst{
								Value: 15,
							},
							Op: "+",
						},
					},

					&lyx.ResTarget{
						Name: "prcp",
					},
				},

				Where: &lyx.AExprOp{
					Left: &lyx.AExprOp{
						Left: &lyx.ColumnRef{
							TableAlias: "",
							ColName:    "city",
						},
						Right: &lyx.AExprSConst{
							Value: "San Francisco",
						},
						Op: "=",
					},
					Right: &lyx.AExprOp{
						Left: &lyx.ColumnRef{
							TableAlias: "",
							ColName:    "date",
						},
						Right: &lyx.AExprSConst{
							Value: "2003-07-03",
						},
						Op: "=",
					},
					Op: "AND",
				},
			},
			err: nil,
		},
	} {
		tmp, _, err := lyx.Parse(tt.query)

		assert.NoError(err, "query %s", tt.query)

		assert.Equal(tt.exp, tmp[0], tt.query)
	}
}

func TestDelete(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query string
		exp   lyx.Node
		err   error
	}

	for _, tt := range []tcase{

		{
			query: `
DELETE FROM rel_rel
USING condition
WHERE condition.some = 0 
AND (shard_id, namespace_id, workflow_id, run_id, type, id, name) IN (
($12::int, $13::bytea, $14, $15::bytea, $16::int, $17::bigint, $18))
			`,
			exp: &lyx.Delete{
				TableRef: &lyx.RangeVar{
					RelationName: "rel_rel",
					SchemaName:   "",
					Alias:        "",
				},
				Where: &lyx.AExprOp{
					Left: &lyx.AExprOp{
						Left: &lyx.ColumnRef{
							ColName:    "some",
							TableAlias: "condition",
						},
						Right: &lyx.AExprIConst{Value: 0},
						Op:    "=",
					},
					Right: &lyx.AExprIn{
						Expr:    nil,
						SubLink: &lyx.AExprList{List: []lyx.Node{nil}},
						Op:      "IN",
					},
					Op: "AND",
				},
			},
			err: nil,
		},

		/* delete without where */
		{
			query: "DELETE FROM films;",
			exp: &lyx.Delete{
				TableRef: &lyx.RangeVar{
					RelationName: "films",
					SchemaName:   "",
					Alias:        "",
				},
				Where: &lyx.AExprEmpty{},
			},
			err: nil,
		},

		/* simple delete */
		{
			query: "DELETE FROM films WHERE kind <> 'Musical';",
			exp: &lyx.Delete{
				TableRef: &lyx.RangeVar{
					RelationName: "films",
					SchemaName:   "",
					Alias:        "",
				},
				Where: &lyx.AExprOp{
					Left: &lyx.ColumnRef{
						TableAlias: "",
						ColName:    "kind",
					},
					Right: &lyx.AExprSConst{
						Value: "Musical",
					},
					Op: "<>",
				},
			},
			err: nil,
		},

		/* simple delete with returning */
		{
			query: "DELETE FROM tasks WHERE status = 'DONE' RETURNING *;",
			exp: &lyx.Delete{
				Returning: []lyx.Node{
					&lyx.AExprEmpty{},
				},
				TableRef: &lyx.RangeVar{
					RelationName: "tasks",
					SchemaName:   "",
					Alias:        "",
				},
				Where: &lyx.AExprOp{
					Left: &lyx.ColumnRef{
						TableAlias: "",
						ColName:    "status",
					},
					Right: &lyx.AExprSConst{
						Value: "DONE",
					},
					Op: "=",
				},
			},
			err: nil,
		},
	} {
		tmp, _, err := lyx.Parse(tt.query)

		assert.NoError(err, "query %s", tt.query)

		assert.Equal(tt.exp, tmp[0], tt.query)
	}
}

func TestCopy(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query string
		exp   lyx.Node
		err   error
	}

	for _, tt := range []tcase{
		/* copy with where */
		{
			query: "COPY (SELECT * FROM country WHERE country_name = 'R') TO  STDOUT",
			exp: &lyx.Copy{
				IsFrom: false,
				SubStmt: &lyx.Select{
					TargetList: []lyx.Node{
						&lyx.AExprEmpty{},
					},
					FromClause: []lyx.FromClauseNode{&lyx.RangeVar{
						RelationName: "country",
					}},
					Where: &lyx.AExprOp{
						Left: &lyx.ColumnRef{
							ColName: "country_name",
						},
						Right: &lyx.AExprSConst{
							Value: "R",
						},
						Op: "=",
					},
				},
			},
			err: nil,
		},
		/* copy with where */
		{
			query: "COPY copy_test FROM STDIN WHERE id <= 30;",
			exp: &lyx.Copy{
				TableRef: &lyx.RangeVar{
					RelationName: "copy_test",
				},
				Where: &lyx.AExprOp{
					Left: &lyx.ColumnRef{
						ColName: "id",
					},
					Right: &lyx.AExprIConst{
						Value: 30,
					},
					Op: "<=",
				},
				IsFrom: true,
			},
			err: nil,
		},
		{
			query: `copy pgbench_accounts from stdin with (freeze on)`,
			exp: &lyx.Copy{
				TableRef: &lyx.RangeVar{
					RelationName: "pgbench_accounts",
				},
				Where:   &lyx.AExprEmpty{},
				IsFrom:  true,
				Options: []lyx.Node{&lyx.Option{Name: "freeze", Arg: &lyx.AExprSConst{Value: "true"}}},
			},
			err: nil,
		},
		{
			query: `copy copy_test from stdin using delimiters ';'`,
			exp: &lyx.Copy{
				TableRef: &lyx.RangeVar{
					RelationName: "copy_test",
				},
				Where:   &lyx.AExprEmpty{},
				IsFrom:  true,
				Options: []lyx.Node{&lyx.Option{Name: "delimiter", Arg: &lyx.AExprSConst{Value: ";"}}},
			},
			err: nil,
		},
		{
			query: `copy copy_test from stdin with (ON_ERROR ignore, force_null true)`,
			exp: &lyx.Copy{
				TableRef: &lyx.RangeVar{
					RelationName: "copy_test",
				},
				Where:  &lyx.AExprEmpty{},
				IsFrom: true,
				Options: []lyx.Node{
					&lyx.Option{Name: "ON_ERROR", Arg: &lyx.AExprSConst{Value: "ignore"}},
					&lyx.Option{Name: "force_null", Arg: &lyx.AExprSConst{Value: "true"}},
				},
			},
			err: nil,
		},
		{
			query: `COPY "eed78c80-dcd0-4556-96fd-0e9cf091c175_2025-01-01_xxx" ( uid, data ) FROM STDIN  WITH (DELIMITER '|', ON_ERROR ignore) /* __spqr__allow_multishard: true */;`,
			exp: &lyx.Copy{
				TableRef: &lyx.RangeVar{
					RelationName: "eed78c80-dcd0-4556-96fd-0e9cf091c175_2025-01-01_xxx",
				},
				Columns: []string{
					"uid",
					"data",
				},
				Where:  &lyx.AExprEmpty{},
				IsFrom: true,
				Options: []lyx.Node{
					&lyx.Option{Name: "DELIMITER", Arg: &lyx.AExprSConst{Value: "|"}},
					&lyx.Option{Name: "ON_ERROR", Arg: &lyx.AExprSConst{Value: "ignore"}},
				},
			},
			err: nil,
		},
		{
			query: `copy copy_test(id,name) from stdin with (delimiter ';')`,
			exp: &lyx.Copy{
				TableRef: &lyx.RangeVar{
					RelationName: "copy_test",
				},
				Columns: []string{"id", "name"},
				Where:   &lyx.AExprEmpty{},
				IsFrom:  true,
				Options: []lyx.Node{&lyx.Option{Name: "delimiter", Arg: &lyx.AExprSConst{Value: ";"}}},
			},
			err: nil,
		},

		{
			query: `copy copy_test (j) from stdin with (allow_multishard true);`,
			exp: &lyx.Copy{
				TableRef: &lyx.RangeVar{
					RelationName: "copy_test",
				},
				Columns: []string{"j"},
				Where:   &lyx.AExprEmpty{},
				IsFrom:  true,
				Options: []lyx.Node{&lyx.Option{Name: "allow_multishard", Arg: &lyx.AExprSConst{Value: "true"}}},
			},
			err: nil,
		},
	} {
		tmp, _, err := lyx.Parse(tt.query)

		assert.NoError(err, "query %s", tt.query)

		assert.Equal(tt.exp, tmp[0], tt.query)
	}
}

func TestDiscard(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query string
		exp   lyx.Node
		err   error
	}
	for _, tt := range []tcase{
		{
			query: "DISCARD ALL",
			exp: &lyx.DiscardStmt{
				Kind: "ALL",
			},
			err: nil,
		},
		{
			query: "DISCARD PLANS",
			exp: &lyx.DiscardStmt{
				Kind: "PLANS",
			},
			err: nil,
		},
		{
			query: "DISCARD SEQUENCES",
			exp: &lyx.DiscardStmt{
				Kind: "SEQUENCES",
			},
			err: nil,
		},
	} {
		tmp, _, err := lyx.Parse(tt.query)

		assert.NoError(err, "query %s", tt.query)

		assert.Equal(tt.exp, tmp[0], "query %s", tt.query)
	}
}

func TestFuncApplication(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query string
		exp   lyx.Node
		err   error
	}
	for _, tt := range []tcase{
		{
			query: `
				 select 1 from sh.f()`,
			exp: &lyx.Select{
				FromClause: []lyx.FromClauseNode{
					&lyx.SubSelect{
						Arg: &lyx.FuncApplication{
							Name: "f",
						},
					},
				},
				TargetList: []lyx.Node{
					&lyx.AExprIConst{
						Value: 1,
					},
				},
				Where: &lyx.AExprEmpty{},
			},
		},

		{
			query: `
				 select sh.f()`,
			exp: &lyx.Select{

				TargetList: []lyx.Node{
					&lyx.FuncApplication{
						Name: "f",
					},
				},
				Where: &lyx.AExprEmpty{},
			},
		},

		{
			query: `SELECT f(12)`,
			exp: &lyx.Select{
				FromClause: nil,
				Where:      &lyx.AExprEmpty{},
				TargetList: []lyx.Node{
					&lyx.FuncApplication{
						Name: "f",
						Args: []lyx.Node{
							&lyx.AExprIConst{
								Value: 12,
							},
						},
					},
				},
			},
		},

		{
			query: `
				 select 1 from "sh.f" ()`,
			exp: &lyx.Select{
				FromClause: []lyx.FromClauseNode{
					&lyx.SubSelect{
						Arg: &lyx.FuncApplication{
							Name: "sh.f",
						},
					},
				},
				TargetList: []lyx.Node{
					&lyx.AExprIConst{
						Value: 1,
					},
				},
				Where: &lyx.AExprEmpty{},
			},
		},
		{
			query: `select * from __spqr__show('obj')`,
			exp: &lyx.Select{
				FromClause: []lyx.FromClauseNode{
					&lyx.SubSelect{
						Alias: "",
						Arg: &lyx.FuncApplication{
							Name: "__spqr__show",
							Args: []lyx.Node{
								&lyx.AExprSConst{
									Value: "obj",
								},
							},
						},
					},
				},
				Where: &lyx.AExprEmpty{},
				TargetList: []lyx.Node{
					&lyx.AExprEmpty{},
				},
			},
		},
		{
			query: `
				SELECT SUM(r.cd) FILTER (WHERE r.rs = 'applied') 
				FROM ll.ts r
				`,
			exp: &lyx.Select{
				Where: &lyx.AExprEmpty{},
				FromClause: []lyx.FromClauseNode{
					&lyx.RangeVar{
						Alias:        "r",
						SchemaName:   "ll",
						RelationName: "ts",
					},
				},
				TargetList: []lyx.Node{
					&lyx.FuncApplication{
						Name: "SUM",
						Args: []lyx.Node{
							&lyx.ColumnRef{
								ColName:    "cd",
								TableAlias: "r",
							},
						},
					},
				},
			},
		},
		{
			query: `SELECT sh.f(12)`,
			exp: &lyx.Select{
				FromClause: nil,
				Where:      &lyx.AExprEmpty{},
				TargetList: []lyx.Node{
					&lyx.FuncApplication{
						Name: "f",
						Args: []lyx.Node{
							&lyx.AExprIConst{
								Value: 12,
							},
						},
					},
				},
			},
		},
		{
			query: `SELECT f(c.oid) from c`,
			exp: &lyx.Select{
				FromClause: []lyx.FromClauseNode{
					&lyx.RangeVar{
						RelationName: "c",
					},
				},
				Where: &lyx.AExprEmpty{},
				TargetList: []lyx.Node{
					&lyx.FuncApplication{

						Name: "f",
						Args: []lyx.Node{
							&lyx.ColumnRef{
								TableAlias: "c",
								ColName:    "oid",
							},
						},
					},
				},
			},
		},
		{
			query: "INSERT INTO xxtt1 (j, w_id) SELECT a, 20 from unnest(ARRAY[10]) a;",
			exp: &lyx.Insert{
				TableRef: &lyx.RangeVar{RelationName: "xxtt1"},
				Columns:  []string{"j", "w_id"},
				SubSelect: &lyx.Select{
					TargetList: []lyx.Node{
						&lyx.ColumnRef{
							ColName: "a",
						},
						&lyx.AExprIConst{
							Value: 20,
						},
					},
					FromClause: []lyx.FromClauseNode{&lyx.SubSelect{
						Arg: &lyx.FuncApplication{
							Name: "unnest",
							Args: []lyx.Node{nil},
						},
						Alias: "a",
					}},
					Where: &lyx.AExprEmpty{},
				},
			},
			err: nil,
		},

		{
			query: ` UPDATE xxtt1
				set i=a.i, j=a.j
			from unnest(ARRAY[(1,10)]) as a(i int, j int)
			where w_id=20 and xxtt1.j=a.j;`,
			exp: &lyx.Update{
				TableRef: &lyx.RangeVar{RelationName: "xxtt1"},
				SetClause: []lyx.Node{
					&lyx.ResTarget{
						Name: "i",
						Value: &lyx.ColumnRef{
							TableAlias: "a",
							ColName:    "i",
						},
					},
					&lyx.ResTarget{
						Name: "j",
						Value: &lyx.ColumnRef{
							TableAlias: "a",
							ColName:    "j",
						},
					},
				},
				Where: &lyx.AExprOp{
					Left: &lyx.AExprOp{
						Left: &lyx.ColumnRef{
							ColName: "w_id",
						},
						Right: &lyx.AExprIConst{
							Value: 20,
						},
						Op: "=",
					},
					Right: &lyx.AExprOp{
						Left: &lyx.ColumnRef{
							TableAlias: "xxtt1",
							ColName:    "j",
						},
						Right: &lyx.ColumnRef{
							TableAlias: "a",
							ColName:    "j",
						},
						Op: "=",
					},
					Op: "and",
				},
			},
			err: nil,
		},
	} {
		tmp, _, err := lyx.Parse(tt.query)

		assert.NoError(err, "query %s", tt.query)

		assert.Equal(tt.exp, tmp[0], "query %s", tt.query)
	}
}

func TestQuatedSconts(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query string
		exp   lyx.Node
		err   error
	}

	for _, tt := range []tcase{
		{
			query: `SELECT 'hdfshu ''z = a '''`,
			exp: &lyx.Select{
				TargetList: []lyx.Node{
					&lyx.AExprSConst{
						Value: `hdfshu 'z = a '`,
					},
				},
				Where: &lyx.AExprEmpty{},
			},
		},
		{
			query: `
			SELECT '{"name": "val ''in quote''"}'
			`,
			exp: &lyx.Select{
				TargetList: []lyx.Node{
					&lyx.AExprSConst{
						Value: `{"name": "val 'in quote'"}`,
					},
				},
				Where: &lyx.AExprEmpty{},
			},
		},
	} {
		tmp, _, err := lyx.Parse(tt.query)

		assert.NoError(err, "query %s", tt.query)

		assert.Equal(tt.exp, tmp[0], "query %s", tt.query)
	}
}

func TestSelectTargetLists(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query string
		exp   lyx.Node
		err   error
	}

	for _, tt := range []tcase{

		{
			query: `
			SELECT NOT EXISTS (SELECT 1) AS invalid
			`,

			exp: &lyx.Select{
				TargetList: []lyx.Node{
					&lyx.ResTarget{
						Name: "invalid",
						Value: &lyx.AExprNot{
							Arg: &lyx.SubLink{
								Type: lyx.ExistsSubLink,
								SubSelect: &lyx.Select{

									TargetList: []lyx.Node{
										&lyx.AExprIConst{
											Value: 1,
										},
									},
									Where: &lyx.AExprEmpty{},
								},
							},
						},
					},
				},
				Where: &lyx.AExprEmpty{},
			},
			err: nil,
		},

		{
			query: `SELECT current_schema()`,
			exp: &lyx.Select{
				Where: &lyx.AExprEmpty{},
				TargetList: []lyx.Node{
					&lyx.FuncApplication{
						Name: "current_schema",
					},
				},
			},
			err: nil,
		},
		{
			query: "SELECT pg_is_in_recovery(), id FROM tsa_test WHERE id = 22;",
			exp: &lyx.Select{

				TargetList: []lyx.Node{
					&lyx.FuncApplication{
						Name: "pg_is_in_recovery",
					},
					&lyx.ColumnRef{ColName: "id"},
				},
				FromClause: []lyx.FromClauseNode{
					&lyx.RangeVar{
						RelationName: "tsa_test",
					},
				},
				Where: &lyx.AExprOp{
					Left: &lyx.ColumnRef{
						ColName: "id",
					},
					Right: &lyx.AExprIConst{
						Value: 22,
					},
					Op: "=",
				},
			},
			err: nil,
		},
		{
			query: "SELECT NOT pg_is_in_recovery()",
			exp: &lyx.Select{

				TargetList: []lyx.Node{
					&lyx.AExprNot{
						Arg: &lyx.FuncApplication{
							Name: "pg_is_in_recovery",
						},
					},
				},
				FromClause: nil,
				Where:      &lyx.AExprEmpty{},
			},
			err: nil,
		},
		{
			query: "select count(*) from pgbench_branches;",
			exp: &lyx.Select{
				TargetList: []lyx.Node{
					&lyx.FuncApplication{
						Name: "count",
					},
				},
				FromClause: []lyx.FromClauseNode{
					&lyx.RangeVar{
						RelationName: "pgbench_branches",
					},
				},
				Where: &lyx.AExprEmpty{},
			},
			err: nil,
		},
	} {
		tmp, _, err := lyx.Parse(tt.query)

		assert.NoError(err, "query %s", tt.query)

		assert.Equal(tt.exp, tmp[0], "query %s", tt.query)
	}
}

func TestWithComments(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query string
		exp   lyx.Node
		err   error
	}

	for _, tt := range []tcase{
		{
			query: `SELECT /* dfd */ 1 /* njdfjjfd*/`,
			exp: &lyx.Select{
				TargetList: []lyx.Node{
					&lyx.AExprIConst{
						Value: 1,
					},
				},
				Where: &lyx.AExprEmpty{},
			},
		},
		{
			query: "SELECT * /* o lo lo l ol **** *!*&*(&!89**/ FROM  tsa_test WHERE id = 22;",
			exp: &lyx.Select{

				TargetList: []lyx.Node{&lyx.AExprEmpty{}},
				FromClause: []lyx.FromClauseNode{
					&lyx.RangeVar{
						RelationName: "tsa_test",
					},
				},
				Where: &lyx.AExprOp{
					Left: &lyx.ColumnRef{
						ColName: "id",
					},
					Right: &lyx.AExprIConst{
						Value: 22,
					},
					Op: "=",
				},
			},
			err: nil,
		},
	} {
		tmp, _, err := lyx.Parse(tt.query)

		assert.NoError(err, "query %s", tt.query)

		assert.Equal(tt.exp, tmp[0], "query %s", tt.query)
	}
}

func TestJoins(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query string
		exp   lyx.Node
		err   error
	}

	for _, tt := range []tcase{
		{
			query: "SELECT * FROM delivery JOIN orders ON order_id = id;",
			exp: &lyx.Select{
				TargetList: []lyx.Node{&lyx.AExprEmpty{}},
				FromClause: []lyx.FromClauseNode{
					&lyx.JoinExpr{
						Larg: &lyx.RangeVar{
							RelationName: "delivery",
						},
						Rarg: &lyx.RangeVar{
							RelationName: "orders",
						},
						JoinQual: &lyx.AExprOp{
							Left: &lyx.ColumnRef{
								ColName: "order_id",
							},
							Right: &lyx.ColumnRef{
								ColName: "id",
							},
							Op: "=",
						},
					},
				},
				Where: &lyx.AExprEmpty{},
			},
			err: nil,
		},
		{
			query: "SELECT * FROM delivery LEFT JOIN orders ON order_id = id;",
			exp: &lyx.Select{
				TargetList: []lyx.Node{&lyx.AExprEmpty{}},
				FromClause: []lyx.FromClauseNode{
					&lyx.JoinExpr{
						Larg: &lyx.RangeVar{
							RelationName: "delivery",
						},
						Rarg: &lyx.RangeVar{
							RelationName: "orders",
						},

						JoinQual: &lyx.AExprOp{
							Left: &lyx.ColumnRef{
								TableAlias: "",
								ColName:    "order_id",
							},
							Right: &lyx.ColumnRef{
								TableAlias: "",
								ColName:    "id",
							},
							Op: "=",
						},
					},
				},
				Where: &lyx.AExprEmpty{},
			},
			err: nil,
		},

		{
			query: "SELECT * FROM delivery JOIN orders ON order_id = id;",
			exp: &lyx.Select{
				TargetList: []lyx.Node{&lyx.AExprEmpty{}},
				FromClause: []lyx.FromClauseNode{
					&lyx.JoinExpr{
						Larg: &lyx.RangeVar{
							RelationName: "delivery",
						},
						Rarg: &lyx.RangeVar{
							RelationName: "orders",
						},

						JoinQual: &lyx.AExprOp{
							Left: &lyx.ColumnRef{
								ColName: "order_id",
							},
							Right: &lyx.ColumnRef{
								ColName: "id",
							},
							Op: "=",
						},
					},
				},
				Where: &lyx.AExprEmpty{},
			},
			err: nil,
		},

		{
			query: "SELECT * FROM sshjt1 a join sshjt1 b ON TRUE WHERE a.i = 12 AND b.j = a.j;",
			exp: &lyx.Select{
				TargetList: []lyx.Node{&lyx.AExprEmpty{}},
				FromClause: []lyx.FromClauseNode{
					&lyx.JoinExpr{
						Larg: &lyx.RangeVar{
							RelationName: "sshjt1",
							Alias:        "a",
						},
						Rarg: &lyx.RangeVar{
							RelationName: "sshjt1",
							Alias:        "b",
						},

						JoinQual: &lyx.AExprBConst{
							Value: true,
						},
					},
				},
				Where: &lyx.AExprOp{
					Left: &lyx.AExprOp{
						Left: &lyx.ColumnRef{
							ColName:    "i",
							TableAlias: "a",
						},
						Right: &lyx.AExprIConst{
							Value: 12,
						},
						Op: "=",
					},
					Right: &lyx.AExprOp{
						Left: &lyx.ColumnRef{
							ColName:    "j",
							TableAlias: "b",
						},
						Right: &lyx.ColumnRef{
							ColName:    "j",
							TableAlias: "a",
						},
						Op: "=",
					},
					Op: "AND",
				},
			},
			err: nil,
		},
	} {
		tmp, _, err := lyx.Parse(tt.query)

		assert.NoError(err, "query %s", tt.query)

		assert.Equal(tt.exp, tmp[0], "query %s", tt.query)
	}

	query := `SELECT xjoin.id FROM xjoin CROSS JOIN LATERAL (SELECT 1 AS one) AS vals WHERE xjoin.id = 15`
	_, _, err := lyx.Parse(query)
	assert.NoError(err, "query %s", query)
}

func TestMisc(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query string
		exp   lyx.Node
		err   error
	}

	for _, tt := range []tcase{

		{
			query: `
			select 1 as exists
			`,
			exp: &lyx.Select{
				Where: &lyx.AExprEmpty{},
				TargetList: []lyx.Node{&lyx.ResTarget{
					Name:  "exists",
					Value: &lyx.AExprIConst{Value: 1},
				}},
			},
		},
		{
			query: "vacuum xx;",
			exp: &lyx.VacuumStmt{
				IsVacuumcmd: true,
			},
			err: nil,
		},

		{
			query: "vacuum sh.xx;",
			exp: &lyx.VacuumStmt{
				IsVacuumcmd: true,
			},
			err: nil,
		},

		{
			query: "truncate sh.xx;",
			exp:   &lyx.Truncate{},
			err:   nil,
		},
		{
			query: "analyze xx;",
			exp:   &lyx.VacuumStmt{},
			err:   nil,
		},
		{
			query: "alter table xx add column i int;",
			exp:   &lyx.Alter{},
			err:   nil,
		},
		{
			query: "cluster xx;",
			exp:   &lyx.Cluster{},
			err:   nil,
		},
		{
			query: "DEALLOCATE ALL;",
			exp:   &lyx.DeallocateStmt{},
			err:   nil,
		},
		{
			query: "DEALLOCATE PREPARE ALL;",
			exp:   &lyx.DeallocateStmt{},
			err:   nil,
		},
		{
			query: "DEALLOCATE x;",
			exp: &lyx.DeallocateStmt{
				Name: "x",
			},
			err: nil,
		},
		{
			query: "DEALLOCATE PREPARE x;",
			exp: &lyx.DeallocateStmt{
				Name: "x",
			},
			err: nil,
		},
		{
			query: ";",
			exp:   nil,
			err:   nil,
		},
		{
			query: "-- comment",
			exp:   nil,
			err:   nil,
		},
		{
			query: "/* comment */",
			exp:   nil,
			err:   nil,
		},

		{
			query: "select 11 /* comment */",
			exp: &lyx.Select{
				TargetList: []lyx.Node{&lyx.AExprIConst{Value: 11}},
				Where:      &lyx.AExprEmpty{},
			},
			err: nil,
		},

		{
			query: "select 0.017264",
			exp: &lyx.Select{
				TargetList: []lyx.Node{&lyx.AExprSConst{Value: "0.017264"}},
				Where:      &lyx.AExprEmpty{},
			},
			err: nil,
		},

		{
			query: "SELECT  * FROM delivery  JOIN  /* comment */ orders ON order_id = id;",
			exp: &lyx.Select{
				TargetList: []lyx.Node{&lyx.AExprEmpty{}},
				FromClause: []lyx.FromClauseNode{
					&lyx.JoinExpr{
						Larg: &lyx.RangeVar{
							RelationName: "delivery",
						},
						Rarg: &lyx.RangeVar{
							RelationName: "orders",
						},

						JoinQual: &lyx.AExprOp{
							Left: &lyx.ColumnRef{
								ColName: "order_id",
							},
							Right: &lyx.ColumnRef{
								ColName: "id",
							},
							Op: "=",
						},
					},
				},
				Where: &lyx.AExprEmpty{},
			},
			err: nil,
		},

		{
			query: "SELECT  * FROM delivery  JOIN  /* comment */ orders ON order_id = id;-- ololol",
			exp: &lyx.Select{
				TargetList: []lyx.Node{&lyx.AExprEmpty{}},
				FromClause: []lyx.FromClauseNode{
					&lyx.JoinExpr{
						Larg: &lyx.RangeVar{
							RelationName: "delivery",
						},
						Rarg: &lyx.RangeVar{
							RelationName: "orders",
						},
						JoinQual: &lyx.AExprOp{
							Left: &lyx.ColumnRef{
								ColName: "order_id",
							},
							Right: &lyx.ColumnRef{
								ColName: "id",
							},
							Op: "=",
						},
					},
				},
				Where: &lyx.AExprEmpty{},
			},
			err: nil,
		},
		{
			query: "SELECT /* comment */  * FROM delivery  JOIN  orders ON order_id = id;",
			exp: &lyx.Select{
				TargetList: []lyx.Node{&lyx.AExprEmpty{}},
				FromClause: []lyx.FromClauseNode{
					&lyx.JoinExpr{
						Larg: &lyx.RangeVar{
							RelationName: "delivery",
						},
						Rarg: &lyx.RangeVar{
							RelationName: "orders",
						},

						JoinQual: &lyx.AExprOp{
							Left: &lyx.ColumnRef{
								ColName: "order_id",
							},
							Right: &lyx.ColumnRef{
								ColName: "id",
							},
							Op: "=",
						},
					},
				},
				Where: &lyx.AExprEmpty{},
			},
			err: nil,
		},
		{
			query: "begin;",
			exp: &lyx.TransactionStmt{
				Kind: lyx.TRANS_STMT_BEGIN,
			},
			err: nil,
		},
		{
			query: "begin transaction read only;",
			exp: &lyx.TransactionStmt{
				Kind: lyx.TRANS_STMT_BEGIN,
				Options: []lyx.TransactionModeItem{
					lyx.TransactionReadOnly,
				},
			},
			err: nil,
		},
		{
			query: "begin read only;",
			exp: &lyx.TransactionStmt{
				Kind: lyx.TRANS_STMT_BEGIN,
				Options: []lyx.TransactionModeItem{
					lyx.TransactionReadOnly,
				},
			},
			err: nil,
		},

		{
			query: "SAVEPOINT s1;",
			exp: &lyx.TransactionStmt{
				Kind: lyx.TRANS_STMT_SAVEPOINT,
			},
			err: nil,
		},
		{
			query: "rollback;",
			exp: &lyx.TransactionStmt{
				Kind: lyx.TRANS_STMT_ROLLBACK,
			},
			err: nil,
		},
		{
			query: "commit;",
			exp: &lyx.TransactionStmt{
				Kind: lyx.TRANS_STMT_COMMIT,
			},
			err: nil,
		},
	} {
		tmp, _, err := lyx.Parse(tt.query)

		assert.NoError(err, "query %s", tt.query)

		assert.Equal(tt.exp, tmp[0], tt.query)
	}
}

func TestInConditions(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query string
		exp   lyx.Node
		err   error
	}

	for _, tt := range []tcase{
		{
			query: `select 1 from sh1.tt where i not in (select 2);`,
			exp: &lyx.Select{
				FromClause: []lyx.FromClauseNode{
					&lyx.RangeVar{
						SchemaName:   "sh1",
						RelationName: "tt",
					},
				},
				TargetList: []lyx.Node{
					&lyx.AExprIConst{Value: 1},
				},
				Where: &lyx.AExprIn{
					Expr: &lyx.ColumnRef{
						ColName: "i",
					},
					Op: "NOTIN",
					SubLink: &lyx.Select{
						TargetList: []lyx.Node{
							&lyx.AExprIConst{Value: 2},
						},
						Where: &lyx.AExprEmpty{},
					},
				},
			},
		},
		{
			query: `select 1 from sh1.tt where tt.i not in (select 2);`,
			exp: &lyx.Select{
				FromClause: []lyx.FromClauseNode{
					&lyx.RangeVar{
						SchemaName:   "sh1",
						RelationName: "tt",
					},
				},
				TargetList: []lyx.Node{
					&lyx.AExprIConst{Value: 1},
				},
				Where: &lyx.AExprIn{
					Expr: &lyx.ColumnRef{
						TableAlias: "tt",
						ColName:    "i",
					},
					Op: "NOTIN",
					SubLink: &lyx.Select{
						TargetList: []lyx.Node{
							&lyx.AExprIConst{Value: 2},
						},
						Where: &lyx.AExprEmpty{},
					},
				},
			},
		},

		{
			query: `select 1 from sh1.tt where sh1.tt.i not in (select 2);`,
			exp: &lyx.Select{
				FromClause: []lyx.FromClauseNode{
					&lyx.RangeVar{
						SchemaName:   "sh1",
						RelationName: "tt",
					},
				},
				TargetList: []lyx.Node{
					&lyx.AExprIConst{Value: 1},
				},
				Where: &lyx.AExprIn{
					Expr: &lyx.ColumnRef{
						TableAlias: "tt",
						ColName:    "i",
					},
					Op: "NOTIN",
					SubLink: &lyx.Select{
						TargetList: []lyx.Node{
							&lyx.AExprIConst{Value: 2},
						},
						Where: &lyx.AExprEmpty{},
					},
				},
			},
		},
		{
			query: "UPDATE rel SET i = i + 1 WHERE i IN (1,2,3,4+5)",
			exp: &lyx.Update{
				TableRef: &lyx.RangeVar{
					RelationName: "rel",
				},
				SetClause: []lyx.Node{
					&lyx.ResTarget{
						Name: "i",
						Value: &lyx.AExprOp{
							Left: &lyx.ColumnRef{
								ColName: "i",
							},
							Right: &lyx.AExprIConst{Value: 1},
							Op:    "+",
						},
					},
				},
				Where: &lyx.AExprIn{
					Expr: &lyx.ColumnRef{
						ColName: "i",
					},

					SubLink: &lyx.AExprList{
						List: []lyx.Node{
							&lyx.AExprIConst{Value: 1},
							&lyx.AExprIConst{Value: 2},
							&lyx.AExprIConst{Value: 3},

							&lyx.AExprOp{
								Left:  &lyx.AExprIConst{Value: 4},
								Right: &lyx.AExprIConst{Value: 5},
								Op:    "+",
							},
						},
					},
					Op: "IN",
				},
			},
			err: nil,
		},
		{
			query: "DELETE FROM rel WHERE i IN (1,2,3,4+5)",
			exp: &lyx.Delete{
				TableRef: &lyx.RangeVar{
					RelationName: "rel",
				},
				Where: &lyx.AExprIn{
					Expr: &lyx.ColumnRef{
						ColName: "i",
					},

					SubLink: &lyx.AExprList{
						[]lyx.Node{
							&lyx.AExprIConst{Value: 1},
							&lyx.AExprIConst{Value: 2},
							&lyx.AExprIConst{Value: 3},

							&lyx.AExprOp{
								Left:  &lyx.AExprIConst{Value: 4},
								Right: &lyx.AExprIConst{Value: 5},
								Op:    "+",
							},
						},
					},
					Op: "IN",
				},
			},
		},
	} {
		tmp, _, err := lyx.Parse(tt.query)

		assert.NoError(err, "query %s", tt.query)

		assert.Equal(tt.exp, tmp[0], tt.query)
	}
}

func TestErrors(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query string
		exp   lyx.Node
		err   error
	}

	for _, tt := range []tcase{
		{
			query: "SELECT * FROM sshjt1 a join sshjt1 b WHERE a.i = 12 ON TRUE;",
			exp:   nil,
			err:   nil,
		},
		{
			query: "SELECT * FROM x WHERE ixxxd = 1 iuwehiuhweui;",
			exp:   nil,
			err:   nil,
		},
	} {
		_, _, err := lyx.Parse(tt.query)

		assert.Error(err, "query %s", tt.query)
	}
}

func TestOperators(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query string
		exp   lyx.Node
		err   error
	}

	for _, tt := range []tcase{
		{
			query: "SELECT 1 ~~~~~~~~ 'dewoijoi'",
			exp: &lyx.Select{
				TargetList: []lyx.Node{&lyx.AExprOp{
					Left:  &lyx.AExprIConst{Value: 1},
					Right: &lyx.AExprSConst{Value: "dewoijoi"},
					Op:    "~~~~~~~~",
				}},
				Where: &lyx.AExprEmpty{},
			},
			err: nil,
		},
		{
			query: "SELECT 1 ~~~^%^%^^~~~~~ 'dewoijoi'",
			exp: &lyx.Select{
				TargetList: []lyx.Node{&lyx.AExprOp{
					Left:  &lyx.AExprIConst{Value: 1},
					Right: &lyx.AExprSConst{Value: "dewoijoi"},
					Op:    "~~~^%^%^^~~~~~",
				}},
				Where: &lyx.AExprEmpty{},
			},
			err: nil,
		},
		{
			query: "SELECT * FROM xxtt1 a WHERE a.w_id = 21 and j + i != 0;'",
			exp: &lyx.Select{
				TargetList: []lyx.Node{&lyx.AExprEmpty{}},
				FromClause: []lyx.FromClauseNode{
					&lyx.RangeVar{
						RelationName: "xxtt1",
						Alias:        "a",
					},
				},
				Where: &lyx.AExprOp{
					Left: &lyx.AExprOp{
						Left: &lyx.ColumnRef{
							ColName:    "w_id",
							TableAlias: "a",
						},
						Right: &lyx.AExprIConst{
							Value: 21,
						},
						Op: "=",
					},
					Right: &lyx.AExprOp{
						Left: &lyx.AExprOp{
							Left: &lyx.ColumnRef{
								ColName: "j",
							},
							Right: &lyx.ColumnRef{
								ColName: "i",
							},
							Op: "+",
						},
						Right: &lyx.AExprIConst{
							Value: 0,
						},
						Op: "!=",
					},
					Op: "and",
				},
			},
			err: nil,
		},
	} {
		tmp, _, err := lyx.Parse(tt.query)

		assert.NoError(err, "query %s", tt.query)

		assert.Equal(tt.exp, tmp[0], tt.query)
	}
}

func TestParams(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query string
		exp   lyx.Node
		err   error
	}

	for _, tt := range []tcase{
		{
			query: "PREPARE P(TEXT) AS SELECT $1",
			exp: &lyx.PrepareStmt{
				Name:     "P",
				QueryLoc: 19,
				Statement: &lyx.Select{
					TargetList: []lyx.Node{
						&lyx.ParamRef{
							Number: 1,
						},
					},
					Where: &lyx.AExprEmpty{},
				},
			},
			err: nil,
		},
		// PREPARE name equals table name used in the query body (issue #3082)
		{
			query: "PREPARE items (INTEGER) AS SELECT v FROM items WHERE id = $1",
			exp: &lyx.PrepareStmt{
				Name:     "items",
				QueryLoc: 27,
				Statement: &lyx.Select{
					TargetList: []lyx.Node{
						&lyx.ColumnRef{ColName: "v"},
					},
					FromClause: []lyx.FromClauseNode{
						&lyx.RangeVar{RelationName: "items"},
					},
					Where: &lyx.AExprOp{
						Op:    "=",
						Left:  &lyx.ColumnRef{ColName: "id"},
						Right: &lyx.ParamRef{Number: 1},
					},
				},
			},
			err: nil,
		},
		{
			query: "EXECUTE P(1, 2, 'a') ",
			exp: &lyx.ExecuteStmt{
				Name: "P",
				Params: []lyx.Node{

					&lyx.AExprIConst{
						Value: 1,
					},
					&lyx.AExprIConst{
						Value: 2,
					},

					&lyx.AExprSConst{
						Value: "a",
					},
				},
			},
			err: nil,
		},
		{
			query: "SELECT * FROM x WHERE i = $1",
			exp: &lyx.Select{
				TargetList: []lyx.Node{&lyx.AExprEmpty{}},
				FromClause: []lyx.FromClauseNode{
					&lyx.RangeVar{RelationName: "x"},
				},
				Where: &lyx.AExprOp{
					Op:    "=",
					Left:  &lyx.ColumnRef{ColName: "i"},
					Right: &lyx.ParamRef{Number: 1},
				},
			},
			err: nil,
		},

		{
			query: "SELECT * FROM sh.x WHERE i = $1",
			exp: &lyx.Select{
				TargetList: []lyx.Node{&lyx.AExprEmpty{}},
				FromClause: []lyx.FromClauseNode{
					&lyx.RangeVar{
						SchemaName:   "sh",
						RelationName: "x",
					},
				},
				Where: &lyx.AExprOp{
					Op:    "=",
					Left:  &lyx.ColumnRef{ColName: "i"},
					Right: &lyx.ParamRef{Number: 1},
				},
			},
			err: nil,
		},
	} {
		tmp, _, err := lyx.Parse(tt.query)

		assert.NoError(err, "query %s", tt.query)

		assert.Equal(tt.exp, tmp[0], tt.query)
	}
}

func TestPrepareQueryLoc(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query      string
		innerQuery string
	}

	for _, tt := range []tcase{
		{
			query:      "PREPARE items (INTEGER) AS SELECT v FROM items WHERE id = $1",
			innerQuery: "SELECT v FROM items WHERE id = $1",
		},
		{
			query:      "PREPARE pair (INTEGER) AS SELECT * FROM pair($1) AS (a INTEGER, b INTEGER)",
			innerQuery: "SELECT * FROM pair($1) AS (a INTEGER, b INTEGER)",
		},
		{
			query:      "PREPARE x AS SELECT 1",
			innerQuery: "SELECT 1",
		},
	} {
		tmp, _, err := lyx.Parse(tt.query)
		assert.NoError(err, "query %s", tt.query)

		ps, ok := tmp[0].(*lyx.PrepareStmt)
		assert.True(ok, "expected PrepareStmt for %s", tt.query)

		// QueryLoc points right at the first token of the inner query.
		got := tt.query[ps.QueryLoc:]
		assert.Equal(tt.innerQuery, got, tt.query)
		assert.NotEqual(lyx.ParseLocUnknown, ps.QueryLoc, tt.query)
	}
}

func TestPrepareDMLQueryLoc(t *testing.T) {
	for _, inner := range []string{
		"INSERT INTO items VALUES ($1)",
		"INSERT INTO items DEFAULT VALUES",
		"UPDATE items SET v = $1",
		"DELETE FROM items WHERE id = $1",
		"WITH w AS (SELECT 1) INSERT INTO items SELECT * FROM w",
		"WITH w AS (SELECT 1) INSERT INTO items DEFAULT VALUES",
		"WITH w AS (SELECT 1) UPDATE items SET v = $1",
		"WITH w AS (SELECT 1) DELETE FROM items WHERE id = $1",
	} {
		for _, prefix := range []string{
			"PREPARE items AS ",
			"PREPARE items(int) AS ",
			"PREPARE items(int) AS /* comment */ ",
			"PREPARE items(int) AS -- comment\n",
			"/* начало */ PREPARE \"запрос\"(int) AS ",
		} {
			query := prefix + inner
			t.Run(query, func(t *testing.T) {
				stmts, _, err := lyx.Parse(query)
				if !assert.NoError(t, err) {
					return
				}
				ps := stmts[0].(*lyx.PrepareStmt)
				assert.Equal(t, lyx.ParseLoc(len(prefix)), ps.QueryLoc)
				assert.Equal(t, inner, query[ps.QueryLoc:])
			})
		}
	}
}

func TestSelectLimitLocs(t *testing.T) {
	assert := assert.New(t)

	for q, exp := range map[string][2]lyx.ParseLoc{
		"SELECT * FROM t LIMIT 2 OFFSET 4":     {16, 24},
		"select * from t where i = 1 limit 7 ": {28, lyx.ParseLocUnknown},
		"SELECT * FROM t OFFSET 10":            {lyx.ParseLocUnknown, 16},
		"SELECT * FROM t WHERE x = 1 LIMIT 3":  {28, lyx.ParseLocUnknown},
	} {
		tmp, _, err := lyx.Parse(q)
		assert.NoError(err, "query %s", q)

		sel, ok := tmp[0].(*lyx.Select)
		assert.True(ok, "expected Select for %s", q)

		sl, ok := sel.Limit.(*lyx.SelectLimit)
		assert.True(ok, "expected SelectLimit for %s", q)

		// CountLoc and OffsetLoc point at the LIMIT and OFFSET tokens.
		assert.Equal(exp[0], sl.CountLoc, "CountLoc for %s", q)
		assert.Equal(exp[1], sl.OffsetLoc, "OffsetLoc for %s", q)
		if sl.CountLoc != lyx.ParseLocUnknown {
			assert.Equal("limit", strings.ToLower(q[sl.CountLoc:sl.CountLoc+5]), q)
		}
		if sl.OffsetLoc != lyx.ParseLocUnknown {
			assert.Equal("offset", strings.ToLower(q[sl.OffsetLoc:sl.OffsetLoc+6]), q)
		}
	}
}

func TestInsertValuesLoc(t *testing.T) {
	assert := assert.New(t)

	for q, exp := range map[string]lyx.ParseLoc{
		`INSERT INTO t (i) VALUES (1)`:              18,
		"insert into t (i, j) values(1, 2)":         21,
		`INSERT INTO t VALUES (1), (2) RETURNING i`: 14,
	} {
		tmp, _, err := lyx.Parse(q)
		assert.NoError(err, "query %s", q)

		ins, ok := tmp[0].(*lyx.Insert)
		assert.True(ok, "expected Insert for %s", q)

		vc, ok := ins.SubSelect.(*lyx.ValueClause)
		if !ok {
			assert.FailNowf("expected ValueClause", "query %s", q)
		}

		// ValuesLoc points right at the VALUES token.
		assert.Equal(exp, vc.ValuesLoc, "ValuesLoc for %s", q)
		assert.Equal("values", strings.ToLower(q[vc.ValuesLoc:vc.ValuesLoc+6]), q)
	}
}

func TestValuesRowLocs(t *testing.T) {
	for _, tt := range []struct {
		query string
		rows  []string
	}{
		{
			query: `/* Привет */ INSERT INTO t (i, j) VALUES (3 /* ) */, 'y'), /* ( */ ((34 + 1), ')') RETURNING i`,
			rows:  []string{`(3 /* ) */, 'y')`, `((34 + 1), ')')`},
		},
		{
			query: `VALUES (1, ')'), (2, '(')`,
			rows:  []string{`(1, ')')`, `(2, '(')`},
		},
		{
			query: "WITH v AS (VALUES (1 -- )\n), (2)) SELECT * FROM v",
			rows:  []string{"(1 -- )\n)", "(2)"},
		},
	} {
		t.Run(tt.query, func(t *testing.T) {
			stmts, _, err := lyx.Parse(tt.query)
			if !assert.NoError(t, err) {
				return
			}

			var values *lyx.ValueClause
			switch stmt := stmts[0].(type) {
			case *lyx.Insert:
				values = stmt.SubSelect.(*lyx.ValueClause)
			case *lyx.Select:
				values = stmt.WithClause[0].SubQuery.(*lyx.ValueClause)
			case *lyx.ValueClause:
				values = stmt
			}
			if !assert.NotNil(t, values) || !assert.Len(t, values.RowLocs, len(values.Values)) {
				return
			}

			rows := make([]string, len(values.RowLocs))
			for i, loc := range values.RowLocs {
				rows[i] = tt.query[loc[0]:loc[1]]
			}
			assert.Equal(t, tt.rows, rows)
		})
	}
}

func TestParamsFail(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query string
		exp   lyx.Node
		err   error
	}

	for _, tt := range []tcase{
		{
			query: "SELECT * FROM x WHERE i > $19999999988998998888999888",
			exp:   nil,
			err:   fmt.Errorf("syntax error"),
		},
	} {
		_, _, err := lyx.Parse(tt.query)

		assert.Error(err, "query %s", tt.query)

	}
}

func TestCreateTableWithPrimaryKey(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query string
		exp   lyx.Node
	}

	for _, tt := range []tcase{
		{
			query: `
			create table IF NOT EXISTS item (
				i_id int not null,
				i_im_id int,
				i_name varchar(24),
				i_price decimal(5,2),
				i_data varchar(50), PRIMARY KEY(i_id) )`,
			exp: &lyx.CreateTable{
				IfNotExists: true,
				TableRv: &lyx.RangeVar{
					RelationName: "item",
				},
				TableElts: []lyx.Node{
					&lyx.TableElt{
						ColName: "i_id",
						ColType: "int",
					},

					&lyx.TableElt{
						ColName: "i_im_id",
						ColType: "int",
					},

					&lyx.TableElt{
						ColName: "i_name",
						ColType: "varchar",
					},

					&lyx.TableElt{
						ColName: "i_price",
						ColType: "decimal",
					},

					&lyx.TableElt{
						ColName: "i_data",
						ColType: "varchar",
					},
					nil,
				},
			},
		},
		{
			query: `create table tt(i int unique);`,
			exp: &lyx.CreateTable{
				TableRv: &lyx.RangeVar{
					RelationName: "tt",
				},
				TableElts: []lyx.Node{
					&lyx.TableElt{
						ColName: "i",
						ColType: "int",
					},
				},
			},
		},
		{
			query: `
			CREATE TABLE tt (
				 id bigserial PRIMARY KEY,
				 page_id integer NOT NULL,
				 royalty_type_id smallint NOT NULL,
				 CONSTRAINT unique_bonds_page_rt_id UNIQUE (page_id, royalty_type_id)
				);
			`,
			exp: &lyx.CreateTable{
				TableRv: &lyx.RangeVar{
					RelationName: "tt",
				},
				TableElts: []lyx.Node{
					&lyx.TableElt{
						ColName: "id",
						ColType: "bigserial",
					},
					&lyx.TableElt{
						ColName: "page_id",
						ColType: "integer",
					},
					&lyx.TableElt{
						ColName: "royalty_type_id",
						ColType: "smallint",
					},
					nil,
				},
			},
		},
	} {
		stmt, _, err := lyx.Parse(tt.query)

		assert.NoError(err, tt.query)

		assert.Equal(tt.exp, stmt[0], tt.query)
	}
}

func TestCreateTableWithCompositePrimaryKey(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query string
		exp   lyx.Node
	}

	for _, tt := range []tcase{
		{
			query: `
			CREATE TABLE b 
				(d TIMESTAMP WITHOUT TIME ZONE,
				e TIMESTAMP(0) WITHOUT TIME ZONE DEFAULT NULL		
				)`,
			exp: &lyx.CreateTable{
				TableRv: &lyx.RangeVar{
					RelationName: "b",
				},
				TableElts: []lyx.Node{
					&lyx.TableElt{
						ColName: "d",
						ColType: "TIMESTAMP",
					},
					&lyx.TableElt{
						ColName: "e",
						ColType: "TIMESTAMP",
					},
				},
			},
		},
		{
			query: `
			create table IF NOT EXISTS customer (
				c_id int not null,
				c_d_id int not null,
				c_w_id int not null,
				c_first varchar(16),
				c_middle char(2),
				c_last varchar(16),
				c_street_1 varchar(20),
				c_street_2 varchar(20),
				c_city varchar(20),
				c_state char(2),
				c_zip char(9),
				c_phone char(16),
				c_credit char(2),
				c_credit_lim bigint,
				c_discount decimal(4,2),
				c_balance decimal(12,2),
				c_ytd_payment decimal(12,2),
				c_payment_cnt int,
				c_delivery_cnt int,c_data text, PRIMARY KEY(c_w_id, c_d_id, c_id) )`,
			exp: &lyx.CreateTable{
				IfNotExists: true,
				TableRv: &lyx.RangeVar{
					RelationName: "customer",
				},
				TableElts: []lyx.Node{
					&lyx.TableElt{
						ColName: "c_id",
						ColType: "int",
					},
					&lyx.TableElt{
						ColName: "c_d_id",
						ColType: "int",
					},

					&lyx.TableElt{
						ColName: "c_w_id",
						ColType: "int",
					},

					&lyx.TableElt{
						ColName: "c_first",
						ColType: "varchar",
					},

					&lyx.TableElt{
						ColName: "c_middle",
						ColType: "char",
					},

					&lyx.TableElt{
						ColName: "c_last",
						ColType: "varchar",
					},
					&lyx.TableElt{
						ColName: "c_street_1",
						ColType: "varchar",
					},
					&lyx.TableElt{
						ColName: "c_street_2",
						ColType: "varchar",
					},

					&lyx.TableElt{
						ColName: "c_city",
						ColType: "varchar",
					},

					&lyx.TableElt{
						ColName: "c_state",
						ColType: "char",
					},

					&lyx.TableElt{
						ColName: "c_zip",
						ColType: "char",
					},

					&lyx.TableElt{
						ColName: "c_phone",
						ColType: "char",
					},

					&lyx.TableElt{
						ColName: "c_credit",
						ColType: "char",
					},

					&lyx.TableElt{
						ColName: "c_credit_lim",
						ColType: "bigint",
					},

					&lyx.TableElt{
						ColName: "c_discount",
						ColType: "decimal",
					},

					&lyx.TableElt{
						ColName: "c_balance",
						ColType: "decimal",
					},

					&lyx.TableElt{
						ColName: "c_ytd_payment",
						ColType: "decimal",
					},

					&lyx.TableElt{
						ColName: "c_payment_cnt",
						ColType: "int",
					},

					&lyx.TableElt{
						ColName: "c_delivery_cnt",
						ColType: "int",
					},

					&lyx.TableElt{
						ColName: "c_data",
						ColType: "text",
					},
					nil,
				},
			},
		},
	} {
		stmt, _, err := lyx.Parse(tt.query)

		assert.NoError(err, tt.query)

		assert.Equal(tt.exp, stmt[0], tt.query)
	}
}

func TestCreateTablePart(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query string
		exp   lyx.Node
	}

	for _, tt := range []tcase{
		{
			query: `
create table xxhash_part_1 partition of xxhash_part for values from ('2024-12-01') to ('2024-12-31');
`,
			exp: &lyx.CreateTable{
				TableRv: &lyx.RangeVar{
					RelationName: "xxhash_part_1",
				},
				PartitionOf: &lyx.RangeVar{
					RelationName: "xxhash_part",
				},
			},
		},
	} {
		_, _, err := lyx.Parse(tt.query)

		assert.NoError(err, tt.query)
	}
}

func TestDrop(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query string
		exp   lyx.Node
	}

	for _, tt := range []tcase{
		{
			query: `create temporary table tt2 () without oids`,
			exp: &lyx.CreateTable{
				TableRv: &lyx.RangeVar{
					RelationName: "tt2",
				},
			},
		},
		{
			query: `
			drop table if exists pgbench_accounts, pgbench_branches, pgbench_history, pgbench_tellers`,
			exp: &lyx.DropTable{
				MissingOk: true,
				TableRv: []lyx.FromClauseNode{
					&lyx.RangeVar{RelationName: "pgbench_accounts"},
					&lyx.RangeVar{RelationName: "pgbench_branches"},
					&lyx.RangeVar{RelationName: "pgbench_history"},
					&lyx.RangeVar{RelationName: "pgbench_tellers"},
				},
			},
		},
		{
			query: "DROP table t;",
			exp: &lyx.DropTable{
				TableRv: []lyx.FromClauseNode{&lyx.RangeVar{SchemaName: "", RelationName: "t"}},
			},
		},
		{
			query: "DROP table public.t, custom.t;",
			exp: &lyx.DropTable{
				TableRv: []lyx.FromClauseNode{&lyx.RangeVar{SchemaName: "public", RelationName: "t"}, &lyx.RangeVar{SchemaName: "custom", RelationName: "t"}},
			},
		},
		{
			query: "DROP table public.t;",
			exp: &lyx.DropTable{
				TableRv: []lyx.FromClauseNode{&lyx.RangeVar{SchemaName: "public", RelationName: "t"}},
			},
		},
	} {
		res, _, err := lyx.Parse(tt.query)

		assert.NoError(err, tt.query)

		assert.Equal(tt.exp, res[0], tt.query)
	}
}

func TestCreateSequence(t *testing.T) {
	stmts, _, err := lyx.Parse("CREATE SEQUENCE r_j_seq START WITH 14;")
	assert.NoError(t, err)
	assert.Equal(t, []lyx.Node{&lyx.CreateSequence{}}, stmts)
}

func TestCreateFail(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query string
	}

	for _, tt := range []tcase{
		{
			query: "create table SELECT ( i int )",
		},
		{
			query: "create table ASYMMETRIC ( i int )",
		},
		{
			query: "create table TABLESAMPLE ( i int )",
		},
		{
			query: "create table xx ( i SELECT )",
		},
		{
			query: "create table xx ( i WHERE )",
		},
		{
			query: "create table xx ( i AS )",
		}} {
		_, _, err := lyx.Parse(tt.query)
		assert.Error(err, tt.query)
	}
}

func TestTruncateTable(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query string
		exp   lyx.Node
		err   error
	}
	for _, tt := range []tcase{
		{
			query: `
			truncate table pgbench_accounts, pgbench_branches, pgbench_history, pgbench_tellers
			`,

			exp: &lyx.Truncate{},
			err: nil,
		},
		{
			query: `
			TRUNCATE TABLE cashback.daily_check_scan_stat, cashback.checks, cashback.transactions_locks CASCADE
			`,
			exp: &lyx.Truncate{},
			err: nil,
		},
	} {
		tmp, _, err := lyx.Parse(tt.query)

		assert.NoError(err)

		assert.Equal(tt.exp, tmp[0], tt.query)
	}
}

func TestLockTable(t *testing.T) {
	for _, tt := range []struct {
		mode string
		exp  int
	}{
		{"", lyx.AccessExclusiveLock},
		{"ACCESS SHARE", lyx.AccessShareLock},
		{"ROW SHARE", lyx.RowShareLock},
		{"ROW EXCLUSIVE", lyx.RowExclusiveLock},
		{"SHARE UPDATE EXCLUSIVE", lyx.ShareUpdateExclusiveLock},
		{"SHARE", lyx.ShareLock},
		{"SHARE ROW EXCLUSIVE", lyx.ShareRowExclusiveLock},
		{"EXCLUSIVE", lyx.ExclusiveLock},
		{"ACCESS EXCLUSIVE", lyx.AccessExclusiveLock},
	} {
		query := "LOCK TABLE t"
		if tt.mode != "" {
			query += " IN " + tt.mode + " MODE"
		}
		res, _, err := lyx.Parse(query)
		assert.NoError(t, err, query)
		assert.Equal(t, []lyx.Node{&lyx.LockStmt{
			Relations: []lyx.FromClauseNode{&lyx.RangeVar{RelationName: "t"}},
			Mode:      tt.exp,
		}}, res, query)
	}

	for _, tt := range []struct {
		query string
		exp   *lyx.LockStmt
	}{
		{
			query: "LOCK t NOWAIT;",
			exp: &lyx.LockStmt{
				Relations: []lyx.FromClauseNode{&lyx.RangeVar{RelationName: "t"}},
				Mode:      lyx.AccessExclusiveLock,
				Nowait:    true,
			},
		},
		{
			query: `lock table only public.t, only (other), "Schema"."Table" * in share mode nowait;`,
			exp: &lyx.LockStmt{
				Relations: []lyx.FromClauseNode{
					&lyx.RangeVar{SchemaName: "public", RelationName: "t", Only: true},
					&lyx.RangeVar{RelationName: "other", Only: true},
					&lyx.RangeVar{SchemaName: "Schema", RelationName: "Table"},
				},
				Mode:   lyx.ShareLock,
				Nowait: true,
			},
		},
		{
			query: "LOCK lock, access, exclusive, mode, nowait;",
			exp: &lyx.LockStmt{
				Relations: []lyx.FromClauseNode{
					&lyx.RangeVar{RelationName: "lock"},
					&lyx.RangeVar{RelationName: "access"},
					&lyx.RangeVar{RelationName: "exclusive"},
					&lyx.RangeVar{RelationName: "mode"},
					&lyx.RangeVar{RelationName: "nowait"},
				},
				Mode: lyx.AccessExclusiveLock,
			},
		},
	} {
		res, _, err := lyx.Parse(tt.query)
		assert.NoError(t, err, tt.query)
		assert.Equal(t, []lyx.Node{tt.exp}, res, tt.query)
	}
}

func TestLockTableInvalid(t *testing.T) {
	for _, query := range []string{
		"LOCK TABLE",
		"LOCK t IN MODE",
		"LOCK t IN ROW MODE",
		"LOCK t IN SHARE",
		"LOCK t NOWAIT IN SHARE MODE",
		"LOCK t SKIP LOCKED",
		"LOCK t AS alias",
		"LOCK ONLY t *",
	} {
		_, _, err := lyx.Parse(query)
		assert.Error(t, err, query)
	}
}

func TestCreateTableWith(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query string
		exp   lyx.Node
		err   error
	}

	for _, tt := range []tcase{
		{
			query: `
			create table 
				pgbench_tellers(tid int not null,bid int,tbalance int,filler char(84)) with (fillfactor=100)
			`,
			exp: &lyx.CreateTable{
				TableRv: &lyx.RangeVar{
					RelationName: "pgbench_tellers",
				},
				TableElts: []lyx.Node{
					&lyx.TableElt{
						ColName: "tid",
						ColType: "int",
					},
					&lyx.TableElt{
						ColName: "bid",
						ColType: "int",
					},
					&lyx.TableElt{

						ColName: "tbalance",
						ColType: "int",
					}, &lyx.TableElt{
						ColName: "filler",
						ColType: "char",
					},
				},
			},
			err: nil,
		},
	} {
		tmp, _, err := lyx.Parse(tt.query)

		assert.NoError(err, tt.query)

		assert.Equal(tt.exp, tmp[0], tt.query)
	}
}

func TestCreateSuccess(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query string
		exp   lyx.Node
		err   error
	}

	for _, tt := range []tcase{
		{
			query: "create table xx ( ADMIN int, ATOMIC int, CLASS int)",
			exp: &lyx.CreateTable{
				TableRv: &lyx.RangeVar{
					RelationName: "xx",
				},
				TableElts: []lyx.Node{
					&lyx.TableElt{
						ColName: "ADMIN",
						ColType: "int",
					}, &lyx.TableElt{
						ColName: "ATOMIC",
						ColType: "int",
					}, &lyx.TableElt{
						ColName: "CLASS",
						ColType: "int",
					},
				},
			},
			err: nil,
		},
		{
			query: "create table xx ( i0 BINARY, i1 CURRENT_SCHEMA, i2 IS, i3 JOIN, i4 NOTNULL, i5 TABLESAMPLE)",
			exp: &lyx.CreateTable{
				TableRv: &lyx.RangeVar{
					RelationName: "xx",
				},
				TableElts: []lyx.Node{
					&lyx.TableElt{
						ColName: "i0",
						ColType: "BINARY",
					}, &lyx.TableElt{
						ColName: "i1",
						ColType: "CURRENT_SCHEMA",
					}, &lyx.TableElt{
						ColName: "i2",
						ColType: "IS",
					}, &lyx.TableElt{
						ColName: "i3",
						ColType: "JOIN",
					}, &lyx.TableElt{
						ColName: "i4",
						ColType: "NOTNULL",
					}, &lyx.TableElt{
						ColName: "i5",
						ColType: "TABLESAMPLE",
					},
				},
			},
			err: nil,
		},
		{
			query: "create table JSON_ARRAYAGG ( i int )",
			exp: &lyx.CreateTable{
				TableRv: &lyx.RangeVar{
					RelationName: "JSON_ARRAYAGG",
				},
				TableElts: []lyx.Node{
					&lyx.TableElt{
						ColName: "i",
						ColType: "int",
					},
				},
			},
			err: nil,
		},
		{
			query: "create table XMLTABLE ( i int )",
			exp: &lyx.CreateTable{
				TableRv: &lyx.RangeVar{
					RelationName: "XMLTABLE",
				},
				TableElts: []lyx.Node{
					&lyx.TableElt{
						ColName: "i",
						ColType: "int",
					},
				},
			},
			err: nil,
		}} {
		tmp, _, err := lyx.Parse(tt.query)

		assert.NoError(err, tt.query)

		assert.Equal(tt.exp, tmp[0], tt.query)
	}
}

func TestCte(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query string
		exp   lyx.Node
		err   error
	}

	for _, tt := range []tcase{
		{
			query: `
			WITH vals (a, b, c) AS (
				VALUES (
					'string1'::TEXT,
					'824b88ab-462e-4ff6-bd51-be5e36054431'::UUID,
					'12345'::TEXT
				)
			)
			UPDATE limits.t_counters set i = i + 1;
			`,
			exp: &lyx.Update{
				TableRef: &lyx.RangeVar{
					SchemaName:   "limits",
					RelationName: "t_counters",
				},

				SetClause: []lyx.Node{
					&lyx.ResTarget{
						Name: "i",
						Value: &lyx.AExprOp{
							Left: &lyx.ColumnRef{
								ColName: "i",
							},
							Right: &lyx.AExprIConst{Value: 1},
							Op:    "+",
						},
					},
				},
				WithClause: []*lyx.CommonTableExpr{
					{
						Name:     "vals",
						NameList: []string{"a", "b", "c"},
						SubQuery: &lyx.ValueClause{
							ValuesLoc: 33,
							RowLocs:   [][2]lyx.ParseLoc{{40, 139}},
							Values: [][]lyx.Node{
								{
									&lyx.AExprSConst{
										Value: "string1",
									},

									&lyx.AExprSConst{
										Value: "824b88ab-462e-4ff6-bd51-be5e36054431",
									},

									&lyx.AExprSConst{
										Value: "12345",
									},
								},
							},
						},
					},
				},
				Where: &lyx.AExprEmpty{},
			},
			err: nil,
		},
		{
			query: `
			insert into tt
with c1 as (values(1,2,3), (2,3,4), (3,4,5)) select * from c1;	
			`,
			exp: &lyx.Insert{
				TableRef: &lyx.RangeVar{
					RelationName: "tt",
				},
				SubSelect: &lyx.Select{
					FromClause: []lyx.FromClauseNode{
						&lyx.RangeVar{RelationName: "c1"},
					},
					WithClause: []*lyx.CommonTableExpr{
						{
							Name: "c1",
							SubQuery: &lyx.ValueClause{
								ValuesLoc: 31,
								RowLocs:   [][2]lyx.ParseLoc{{37, 44}, {46, 53}, {55, 62}},
								Values: [][]lyx.Node{
									{
										&lyx.AExprIConst{
											Value: 1,
										},
										&lyx.AExprIConst{
											Value: 2,
										},
										&lyx.AExprIConst{
											Value: 3,
										},
									},
									{
										&lyx.AExprIConst{
											Value: 2,
										},
										&lyx.AExprIConst{
											Value: 3,
										},
										&lyx.AExprIConst{
											Value: 4,
										},
									},
									{
										&lyx.AExprIConst{
											Value: 3,
										},
										&lyx.AExprIConst{
											Value: 4,
										},
										&lyx.AExprIConst{
											Value: 5,
										},
									},
								},
							},
						},
					},
					Where: &lyx.AExprEmpty{},
					TargetList: []lyx.Node{
						&lyx.AExprEmpty{},
					},
				},
			},
			err: nil,
		},
		{
			query: `
with cte (i) as (values (12), (13))
select * from tbl inner join cte on tbl.i = cte.i;
			`,
			exp: &lyx.Select{
				WithClause: []*lyx.CommonTableExpr{
					{
						SubQuery: &lyx.ValueClause{
							ValuesLoc: 18,
							RowLocs:   [][2]lyx.ParseLoc{{25, 29}, {31, 35}},
							Values: [][]lyx.Node{
								{
									&lyx.AExprIConst{
										Value: 12,
									},
								},
								{
									&lyx.AExprIConst{
										Value: 13,
									},
								},
							},
						},
						Name: "cte",
					},
				},
				FromClause: []lyx.FromClauseNode{
					&lyx.JoinExpr{
						Larg: &lyx.RangeVar{
							RelationName: "tbl",
						},
						Rarg: &lyx.RangeVar{
							RelationName: "cte",
						},
					},
				},
				Where: &lyx.AExprEmpty{},
				TargetList: []lyx.Node{
					&lyx.AExprEmpty{},
				},
			},
			err: nil,
		},

		{
			query: `
			WITH xxxx AS (
				SELECT * from t where i = 1
			) 
			SELECT * from xxxx WHERE i = 2;
			`,
			exp: &lyx.Select{
				FromClause: []lyx.FromClauseNode{
					&lyx.RangeVar{
						RelationName: "xxxx",
					},
				},
				Where: &lyx.AExprOp{
					Left: &lyx.ColumnRef{
						ColName: "i",
					},
					Right: &lyx.AExprIConst{Value: 2},
					Op:    "=",
				},
				TargetList: []lyx.Node{
					&lyx.AExprEmpty{},
				},

				WithClause: []*lyx.CommonTableExpr{
					{
						Name: "xxxx",
						SubQuery: &lyx.Select{
							FromClause: []lyx.FromClauseNode{
								&lyx.RangeVar{
									RelationName: "t",
								},
							},
							Where: &lyx.AExprOp{
								Left: &lyx.ColumnRef{
									ColName: "i",
								},
								Right: &lyx.AExprIConst{Value: 1},
								Op:    "=",
							},
							TargetList: []lyx.Node{
								&lyx.AExprEmpty{},
							},
						},
					},
				},
			},
			err: nil,
		},

		{
			query: `
			WITH xxxx AS (
				SELECT * from t where i = 1
			) 
			SELECT * from xxxx WHERE i = 2
			LIMIT 1;
			`,
			exp: &lyx.Select{
				FromClause: []lyx.FromClauseNode{
					&lyx.RangeVar{
						RelationName: "xxxx",
					},
				},
				Where: &lyx.AExprOp{
					Left: &lyx.ColumnRef{
						ColName: "i",
					},
					Right: &lyx.AExprIConst{Value: 2},
					Op:    "=",
				},
				TargetList: []lyx.Node{
					&lyx.AExprEmpty{},
				},

				WithClause: []*lyx.CommonTableExpr{
					{
						Name: "xxxx",
						SubQuery: &lyx.Select{
							FromClause: []lyx.FromClauseNode{
								&lyx.RangeVar{
									RelationName: "t",
								},
							},
							Where: &lyx.AExprOp{
								Left: &lyx.ColumnRef{
									ColName: "i",
								},
								Right: &lyx.AExprIConst{Value: 1},
								Op:    "=",
							},
							TargetList: []lyx.Node{
								&lyx.AExprEmpty{},
							},
						},
					},
				},
			},
			err: nil,
		},

		{
			query: `
			WITH xxxx AS (
				SELECT * from t where i = 1
			) 
			SELECT * from xxxx WHERE i = 2
			ORDER BY i;
			`,
			exp: &lyx.Select{
				FromClause: []lyx.FromClauseNode{
					&lyx.RangeVar{
						RelationName: "xxxx",
					},
				},
				Where: &lyx.AExprOp{
					Left: &lyx.ColumnRef{
						ColName: "i",
					},
					Right: &lyx.AExprIConst{Value: 2},
					Op:    "=",
				},
				TargetList: []lyx.Node{
					&lyx.AExprEmpty{},
				},

				WithClause: []*lyx.CommonTableExpr{
					{
						Name: "xxxx",
						SubQuery: &lyx.Select{
							FromClause: []lyx.FromClauseNode{
								&lyx.RangeVar{
									RelationName: "t",
								},
							},
							Where: &lyx.AExprOp{
								Left: &lyx.ColumnRef{
									ColName: "i",
								},
								Right: &lyx.AExprIConst{Value: 1},
								Op:    "=",
							},
							TargetList: []lyx.Node{
								&lyx.AExprEmpty{},
							},
						},
					},
				},
			},
			err: nil,
		},

		{
			query: `
			WITH xxxx AS (
				SELECT * from t where i = 1
			) 
			SELECT * from xxxx WHERE i = 2
			FOR UPDATE;
			`,
			exp: &lyx.Select{
				LockingClause: []lyx.Node{&lyx.LockingClause{Strength: lyx.LCS_FORUPDATE}},
				FromClause: []lyx.FromClauseNode{
					&lyx.RangeVar{
						RelationName: "xxxx",
					},
				},
				Where: &lyx.AExprOp{
					Left: &lyx.ColumnRef{
						ColName: "i",
					},
					Right: &lyx.AExprIConst{Value: 2},
					Op:    "=",
				},
				TargetList: []lyx.Node{
					&lyx.AExprEmpty{},
				},

				WithClause: []*lyx.CommonTableExpr{
					{
						Name: "xxxx",
						SubQuery: &lyx.Select{
							FromClause: []lyx.FromClauseNode{
								&lyx.RangeVar{
									RelationName: "t",
								},
							},
							Where: &lyx.AExprOp{
								Left: &lyx.ColumnRef{
									ColName: "i",
								},
								Right: &lyx.AExprIConst{Value: 1},
								Op:    "=",
							},
							TargetList: []lyx.Node{
								&lyx.AExprEmpty{},
							},
						},
					},
				},
			},
			err: nil,
		},
	} {
		tmp, _, err := lyx.Parse(tt.query)

		assert.NoError(err, tt.query)

		assert.Equal(tt.exp, tmp[0], tt.query)
		break
	}
}

func TestMiscQ(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query string
		exp   lyx.Node
		err   error
	}

	for _, tt := range []tcase{
		{
			query: `select f(1/2);`,
			exp: &lyx.Select{
				Where: &lyx.AExprEmpty{},
				TargetList: []lyx.Node{
					&lyx.FuncApplication{
						Name: "f",
						Args: []lyx.Node{
							&lyx.AExprOp{
								Left: &lyx.AExprIConst{
									Value: 1,
								},
								Right: &lyx.AExprIConst{
									Value: 2,
								},
								Op: "/",
							},
						},
					},
				},
			},
		},

		{
			query: `select  coalesce(1, 0);`,
			exp: &lyx.Select{
				Where: &lyx.AExprEmpty{},
				TargetList: []lyx.Node{
					&lyx.AExprIConst{
						Value: 1,
					},
				},
			},
		},
		{
			query: `select right('wejoiodiw', 1);`,
			exp: &lyx.Select{
				Where: &lyx.AExprEmpty{},
				TargetList: []lyx.Node{
					&lyx.FuncApplication{
						Name: "right",
						Args: []lyx.Node{
							&lyx.AExprSConst{
								Value: "wejoiodiw",
							},
							&lyx.AExprIConst{
								Value: 1,
							},
						},
					},
				},
			},
		},
		{
			query: `SELECT CURRENT_USER`,
			exp: &lyx.Select{
				Where: &lyx.AExprEmpty{},
				TargetList: []lyx.Node{
					&lyx.SVFOP_CURRENT_USER{},
				},
			},
		},
		{
			query: `
			SELECT
				1
			FROM a lc
			LEFT JOIN b irhc USING (reservation_id);
			`,
			exp: &lyx.Select{
				FromClause: []lyx.FromClauseNode{
					&lyx.JoinExpr{
						Larg: &lyx.RangeVar{
							RelationName: "a",
							Alias:        "lc",
						},
						Rarg: &lyx.RangeVar{
							RelationName: "b",
							Alias:        "irhc",
						},
					},
				},
				TargetList: []lyx.Node{
					&lyx.AExprIConst{
						Value: 1,
					},
				},
				Where: &lyx.AExprEmpty{},
			},
			err: nil,
		},

		{
			query: `SELECT 1 AS kek`,
			exp: &lyx.Select{
				Where: &lyx.AExprEmpty{},
				TargetList: []lyx.Node{
					&lyx.ResTarget{
						Name: "kek",
						Value: &lyx.AExprIConst{
							Value: 1,
						},
					},
				},
			},
			err: nil,
		},
		{
			query: `
			select extract(epoch from TIMESTAMP '2024-12-09T21:05:00' AT TIME ZONE 'UTC-8')::integer;
			`,
			exp: &lyx.Select{
				TargetList: []lyx.Node{
					nil,
				},
				Where: &lyx.AExprEmpty{},
			},
			err: nil,
		},
		{
			query: `
			insert into a.b
			TABLE dd
			on conflict do nothing
			returning *`,
			exp: &lyx.Insert{
				Returning: []lyx.Node{
					&lyx.AExprEmpty{},
				},
				TableRef: &lyx.RangeVar{
					SchemaName:   "a",
					RelationName: "b",
				},
				SubSelect: &lyx.Select{
					FromClause: []lyx.FromClauseNode{
						&lyx.RangeVar{
							RelationName: "dd",
						},
					},
					Where: &lyx.AExprEmpty{},
				},

				OnConflict: &lyx.OnConflictClause{
					Action: lyx.ONCONFLICT_NOTHING,
				},
			},
		},
		{
			query: `
			SELECT * from X where id in ( select 1 );
			`,
			exp: &lyx.Select{
				FromClause: []lyx.FromClauseNode{
					&lyx.RangeVar{
						RelationName: "X",
					},
				},
				TargetList: []lyx.Node{
					&lyx.AExprEmpty{},
				},
				Where: &lyx.AExprIn{
					Expr: &lyx.ColumnRef{
						ColName: "id",
					},

					SubLink: &lyx.Select{
						Where: &lyx.AExprEmpty{},
						TargetList: []lyx.Node{
							&lyx.AExprIConst{Value: 1},
						},
					},
					Op: "IN",
				},
			},
			err: nil,
		},

		{
			query: `
			delete from tbl where id in (select id from tbl where i = 12 for update skip locked limit 1)
			and i = 12 returning *;
			`,
			exp: &lyx.Delete{
				Returning: []lyx.Node{
					&lyx.AExprEmpty{},
				},
				TableRef: &lyx.RangeVar{
					RelationName: "tbl",
				},
				Where: &lyx.AExprOp{
					Left: &lyx.AExprIn{

						Expr: &lyx.ColumnRef{
							ColName: "id",
						},
						SubLink: &lyx.Select{
							LockingClause: []lyx.Node{&lyx.LockingClause{Strength: lyx.LCS_FORUPDATE, WaitPolicy: lyx.LockWaitSkip}},
							Limit: &lyx.SelectLimit{
								OffsetLoc: lyx.ParseLocUnknown,
								CountLoc:  88,
								LimitCount: &lyx.AExprIConst{
									Value: 1,
								},
							},
							FromClause: []lyx.FromClauseNode{
								&lyx.RangeVar{
									RelationName: "tbl",
								},
							},
							Where: &lyx.AExprOp{
								Left:  &lyx.ColumnRef{ColName: "i"},
								Right: &lyx.AExprIConst{Value: 12},
								Op:    "=",
							},
							TargetList: []lyx.Node{&lyx.ColumnRef{ColName: "id"}},
						},
						Op: "IN",
					},
					Right: &lyx.AExprOp{
						Left: &lyx.ColumnRef{
							ColName: "i",
						},
						Right: &lyx.AExprIConst{
							Value: 12,
						},
						Op: "=",
					},
					Op: "and",
				},
			},
			err: nil,
		},
		{
			query: `
		 DELETE FROM
		 	cl_m
			 WHERE s_id =
			 ANY(ARRAY(SELECT s_id
				FROM cl_m
				WHERE mem_par = '0'
				AND r_e < '2024-01-23 10:18:52.937505Z'))
		 `,
			exp: &lyx.Delete{
				TableRef: &lyx.RangeVar{
					RelationName: "cl_m",
				},
				Where: &lyx.AExprOp{
					Left: &lyx.ColumnRef{
						ColName: "s_id",
					},
					Right: &lyx.FuncApplication{
						Name: "ANY",
						Args: []lyx.Node{
							&lyx.SubLink{
								Type: lyx.ArraySubLink,
								SubSelect: &lyx.Select{
									FromClause: []lyx.FromClauseNode{
										&lyx.RangeVar{
											RelationName: "cl_m",
										},
									},
									TargetList: []lyx.Node{
										&lyx.ColumnRef{
											ColName: "s_id",
										},
									},
									Where: &lyx.AExprOp{
										Left: &lyx.AExprOp{
											Left: &lyx.ColumnRef{
												ColName: "mem_par",
											},
											Right: &lyx.AExprSConst{
												Value: "0",
											},
											Op: "=",
										},
										Right: &lyx.AExprOp{

											Left: &lyx.ColumnRef{
												ColName: "r_e",
											},
											Right: &lyx.AExprSConst{
												Value: "2024-01-23 10:18:52.937505Z",
											},
											Op: "<",
										},
										Op: "AND",
									},
								},
							},
						},
					},
					Op: "=",
				},
			},
			err: nil,
		},
		// {
		// 	query: `
		// SELECT n.nspname as "Schema",
		//   c.relname as "Name",
		//   CASE c.relkind WHEN 'r' THEN 'table' WHEN 'v' THEN 'view' WHEN 'm' THEN 'materialized view' WHEN 'i' THEN 'index' WHEN 'S' THEN 'sequence' WHEN 't' THEN 'TOAST table' WHEN 'f' THEN 'foreign table' WHEN 'p' THEN 'partitioned table' WHEN 'I' THEN 'partitioned index' END as "Type",
		//   pg_catalog.pg_get_userbyid(c.relowner) as "Owner"
		// FROM pg_catalog.pg_class c
		//      LEFT JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
		//      LEFT JOIN pg_catalog.pg_am am ON am.oid = c.relam
		// WHERE c.relkind IN ('r','p','v','m','S','f','')
		//       AND n.nspname <> 'pg_catalog'
		//       AND n.nspname !~ '^pg_toast'
		//       AND n.nspname <> 'information_schema'
		//   AND pg_catalog.pg_table_is_visible(c.oid)
		// ORDER BY 1,2;
		// `,
		// 	err: nil,
		// },
		{
			query: `
		INSERT INTO warehouse1
				(w_id, w_name, w_street_1, w_street_2, w_city, w_state, w_zip, w_tax, w_ytd)
		VALUES (1, 'name-vjxqu','street1-qkfzdggwut','street2-jxuhvhtqct', 'city-irchbmwruo', 'er', 'zip-26599', 0.017264,300000);
					`,
			exp: &lyx.Insert{
				TableRef: &lyx.RangeVar{
					SchemaName:   "",
					RelationName: "warehouse1",
				},
				Columns: []string{
					"w_id",
					"w_name",
					"w_street_1",
					"w_street_2",
					"w_city",
					"w_state",
					"w_zip",
					"w_tax",
					"w_ytd",
				},
				SubSelect: &lyx.ValueClause{
					ValuesLoc: 109,
					RowLocs:   [][2]lyx.ParseLoc{{116, 230}},
					Values: [][]lyx.Node{
						{
							&lyx.AExprIConst{
								Value: 1,
							},
							&lyx.AExprSConst{
								Value: "name-vjxqu",
							},
							&lyx.AExprSConst{
								Value: "street1-qkfzdggwut",
							},
							&lyx.AExprSConst{
								Value: "street2-jxuhvhtqct",
							},
							&lyx.AExprSConst{
								Value: "city-irchbmwruo",
							},
							&lyx.AExprSConst{
								Value: "er",
							},
							&lyx.AExprSConst{
								"zip-26599",
							},
							&lyx.AExprSConst{
								"0.017264",
							},
							&lyx.AExprIConst{
								300000,
							},
						},
					},
				},
			},
			err: nil,
		},
		{
			query: `
					SET SESSION CHARACTERISTICS AS TRANSACTION ISOLATION LEVEL READ COMMITTED
					`,
			exp: &lyx.VariableSetStmt{
				Session: false,
				IsLocal: false,
				Default: false,
				Name:    "",
				Value:   nil,
				Kind:    "SET",
				TxMode: []lyx.TransactionModeItem{
					0,
				},
			},
			err: nil,
		},
		{
			query: `
					select ttt.i from ttt;
					`,
			exp: &lyx.Select{
				TargetList: []lyx.Node{
					&lyx.ColumnRef{
						TableAlias: "ttt",
						ColName:    "i",
					},
				},
				FromClause: []lyx.FromClauseNode{
					&lyx.RangeVar{
						RelationName: "ttt",
					},
				},
				Where: &lyx.AExprEmpty{},
			},
			err: nil,
		},

		{
			query: `
					UPDATE customer1
					    SET c_balance= -4755.000000, c_ytd_payment=4755.000000
					WHERE c_w_id = 1
					AND c_d_id=1
					AND c_id=963
					`,
			exp: &lyx.Update{
				TableRef: &lyx.RangeVar{
					RelationName: "customer1",
				},
				SetClause: []lyx.Node{
					&lyx.ResTarget{
						Name:  "c_balance",
						Value: &lyx.AExprSConst{Value: "-4755.000000"},
					},

					&lyx.ResTarget{
						Name:  "c_ytd_payment",
						Value: &lyx.AExprSConst{Value: "4755.000000"},
					},
				},
				Where: &lyx.AExprOp{
					Op: "AND",
					Left: &lyx.AExprOp{
						Left: &lyx.AExprOp{
							Left: &lyx.ColumnRef{
								ColName: "c_w_id",
							},
							Right: &lyx.AExprIConst{
								Value: 1,
							},
							Op: "=",
						},
						Right: &lyx.AExprOp{
							Left: &lyx.ColumnRef{
								ColName: "c_d_id",
							},
							Right: &lyx.AExprIConst{
								Value: 1,
							},
							Op: "=",
						},
						Op: "AND",
					},
					Right: &lyx.AExprOp{
						Left: &lyx.ColumnRef{
							ColName: "c_id",
						},
						Right: &lyx.AExprIConst{
							Value: 963,
						},
						Op: "=",
					},
				},
			},
			err: nil,
		},
	} {
		tmp, _, err := lyx.Parse(tt.query)

		assert.NoError(err, tt.query)

		assert.Equal(tt.exp, tmp[0], tt.query)
	}
}

func TestExplain(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query string
		exp   lyx.Node
		err   error
	}

	for _, tt := range []tcase{
		{
			query: `
			EXPLAIN select 1
`,
			exp: &lyx.ExplainStmt{
				Query: &lyx.Select{
					Where: &lyx.AExprEmpty{},
					TargetList: []lyx.Node{
						&lyx.AExprIConst{
							Value: 1,
						},
					},
				},
			},
			err: nil,
		}, {
			query: `
			EXPLAIN ANALYZE select * from xx;
`,
			exp: &lyx.ExplainStmt{
				Query: &lyx.Select{
					Where: &lyx.AExprEmpty{},
					FromClause: []lyx.FromClauseNode{
						&lyx.RangeVar{
							RelationName: "xx",
						},
					},
					TargetList: []lyx.Node{
						&lyx.AExprEmpty{},
					},
				},
			},
			err: nil,
		},
	} {
		tmp, _, err := lyx.Parse(tt.query)

		assert.NoError(err, tt.query)

		assert.Equal(tt.exp, tmp[0], tt.query)
	}
}

func TestSetStmt(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query string
		exp   lyx.Node
		err   error
	}

	for _, tt := range []tcase{
		{
			query: `
			SET search_path to 'test'
`,
			exp: &lyx.VariableSetStmt{
				Session: false,
				Name:    "search_path",
				Kind:    lyx.VarTypeSet,
				Value: []string{
					"test",
				},
			},
			err: nil,
		},
		{
			query: `
			SET extra_float_digits = 3
`,
			exp: &lyx.VariableSetStmt{
				Session: false,
				Name:    "extra_float_digits",
				Kind:    lyx.VarTypeSet,
				Value: []string{
					"3",
				},
			},
			err: nil,
		},

		{
			query: `
			SET LOCAL extra_float_digits = 3
`,
			exp: &lyx.VariableSetStmt{
				Session: false,
				IsLocal: true,
				Name:    "extra_float_digits",
				Kind:    lyx.VarTypeSet,
				Value: []string{
					"3",
				},
			},
			err: nil,
		},

		{
			query: `
			SET SESSION extra_float_digits = 3
`,
			exp: &lyx.VariableSetStmt{
				Session: true,
				Name:    "extra_float_digits",
				Kind:    lyx.VarTypeSet,
				Value: []string{
					"3",
				},
			},
			err: nil,
		},
		{
			query: `
			SET search_path = 'test'
`,
			exp: &lyx.VariableSetStmt{
				Session: false,
				Name:    "search_path",
				Kind:    lyx.VarTypeSet,
				Value: []string{
					"test",
				},
			},
			err: nil,
		},
		{
			query: `
			set __spqr_lol to 'kek';`,
			exp: &lyx.VariableSetStmt{
				Session: false,
				Name:    "__spqr_lol",
				Kind:    lyx.VarTypeSet,
				Value: []string{
					"kek",
				},
			},
			err: nil,
		},
		{
			query: `
			reset __spqr_lol;`,
			exp: &lyx.VariableSetStmt{
				Session: false,
				Name:    "__spqr_lol",
				Kind:    lyx.VarTypeReset,
			},
			err: nil,
		},
		{
			query: `
			reset ALL;`,
			exp: &lyx.VariableSetStmt{
				Session: false,
				Name:    "ALL",
				Kind:    lyx.VarTypeResetAll,
			},
			err: nil,
		},
		{
			query: `SET NAMES 'utf8';`,
			exp: &lyx.VariableSetStmt{
				Session: false,
				Name:    "client_encoding",
				Kind:    lyx.VarTypeSet,
				Value:   []string{"utf8"},
			},
			err: nil,
		},
		{
			query: `SET NAMES DEFAULT;`,
			exp: &lyx.VariableSetStmt{
				Session: false,
				Name:    "client_encoding",
				Kind:    lyx.VarTypeSet,
			},
			err: nil,
		},
	} {
		tmp, _, err := lyx.Parse(tt.query)

		assert.NoError(err, tt.query)

		assert.Equal(tt.exp, tmp[0], tt.query)
	}
}

func TestShowStmt(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query string
		exp   lyx.Node
		err   error
	}

	for _, tt := range []tcase{
		{
			query: `
			SHOW transaction_read_only
`,
			exp: &lyx.VariableShowStmt{
				Name: "transaction_read_only",
			},
			err: nil,
		},
		{
			query: `
			SHOW all
`,
			exp: &lyx.VariableShowStmt{
				Name: "all",
			},
			err: nil,
		},
	} {
		tmp, _, err := lyx.Parse(tt.query)

		assert.NoError(err, tt.query)

		assert.Equal(tt.exp, tmp[0], tt.query)
	}
}

func TestSetSessionStmt(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query string
		exp   lyx.Node
		err   error
	}

	for _, tt := range []tcase{
		{
			query: `
			SET SESSION CHARACTERISTICS AS TRANSACTION READ ONLY`,
			exp: &lyx.VariableSetStmt{
				Kind: lyx.VarTypeSet,
				TxMode: []lyx.TransactionModeItem{
					lyx.TransactionReadOnly,
				},
			},
			err: nil,
		},
	} {
		tmp, _, err := lyx.Parse(tt.query)

		assert.NoError(err, tt.query)

		assert.Equal(tt.exp, tmp[0], tt.query)
	}
}

func TestStmtWithCast(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query string
		exp   lyx.Node
		err   error
	}

	for _, tt := range []tcase{
		{
			query: `select cast(time '18:00:00' as time(6));`,
			exp: &lyx.Select{
				Where: &lyx.AExprEmpty{},
				TargetList: []lyx.Node{
					nil,
				},
			},
			err: nil,
		},
		{
			query: `
			select cast(now() as timestamp);`,
			exp: &lyx.Select{
				TargetList: []lyx.Node{
					&lyx.FuncApplication{
						Name: "now",
					},
				},
				Where: &lyx.AExprEmpty{},
			},
			err: nil,
		},
	} {
		tmp, _, err := lyx.Parse(tt.query)

		assert.NoError(err, tt.query)

		assert.Equal(tt.exp, tmp[0], tt.query)
	}
}

func TestCteMaterializedOptions(t *testing.T) {
	for _, query := range []string{
		"WITH cte AS MATERIALIZED (SELECT 1) SELECT * FROM cte",
		"WITH cte AS NOT MATERIALIZED (SELECT 1) SELECT * FROM cte",
	} {
		_, _, err := lyx.Parse(query)
		assert.NoError(t, err, query)
	}
}

func TestMultiStmt(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query string
		exp   []lyx.Node
		err   error
	}

	for _, tt := range []tcase{
		{

			query: `select 1; select 2`,
			exp: []lyx.Node{
				&lyx.Select{
					TargetList: []lyx.Node{
						&lyx.AExprIConst{
							Value: 1,
						},
					},

					Where: &lyx.AExprEmpty{},
				},

				&lyx.Select{
					TargetList: []lyx.Node{
						&lyx.AExprIConst{
							Value: 2,
						},
					},

					Where: &lyx.AExprEmpty{},
				},
			},
			err: nil,
		},
	} {
		tmp, _, err := lyx.Parse(tt.query)

		assert.NoError(err, tt.query)

		assert.Equal(tt.exp, tmp, tt.query)
	}
}

func TestStatementLocations(t *testing.T) {
	for _, parts := range [][]string{
		{""},
		{"-- empty ;"},
		{"SELECT 1"},
		{"SELECT 1;", " SELECT 2"},
		{"SELECT 1;", " SELECT 2; -- tail"},
		{";", " /* empty ; */;", " SELECT 1;", ";"},
		{"SELECT 'a;''b';", ` SELECT "a;b";`},
		{"/* начало ; */ SELECT 'ёж;';", " /* __spqr__execute_on: sh2 */ SELECT 2"},
		{"SELECT 1 -- comment ;\n;", " SELECT 2 /* tail ; */"},
		{"BEGIN;", " SET application_name = 'a;b';", " SELECT 1;", " ROLLBACK;"},
	} {
		query := strings.Join(parts, "")
		t.Run(query, func(t *testing.T) {
			stmts, locations, _, err := lyx.ParseWithLocations(query)
			if !assert.NoError(t, err) || !assert.Len(t, locations, len(parts)+1) {
				return
			}
			assert.Len(t, stmts, len(parts))
			assert.Equal(t, 0, locations[0])
			assert.Equal(t, len(query), locations[len(parts)])
			for i, part := range parts {
				assert.Equal(t, part, query[locations[i]:locations[i+1]])
			}
		})
	}

	stmts, locations, pos, err := lyx.ParseWithLocations("SELECT 1; SELECT FROM")
	assert.Error(t, err)
	assert.Nil(t, stmts)
	assert.Nil(t, locations)
	assert.Positive(t, pos)
}

func TestTypeCast(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query string
		exp   lyx.Node
		err   error
	}

	for _, tt := range []tcase{
		{
			query: `
			select 1 from generate_series(1,1) as s(r);`,
			exp: &lyx.Select{
				Where: &lyx.AExprEmpty{},
				FromClause: []lyx.FromClauseNode{
					&lyx.SubSelect{
						Arg: &lyx.FuncApplication{
							Name: "generate_series",
							Args: []lyx.Node{
								&lyx.AExprIConst{
									Value: 1,
								},
								&lyx.AExprIConst{
									Value: 1},
							},
						},
						Alias: "s",
					},
				},
				TargetList: []lyx.Node{
					&lyx.AExprIConst{
						Value: 1,
					},
				},
			},

			err: nil,
		},
		{
			query: `SELECT NULL::pg_cataloh.text;`,
			exp: &lyx.Select{
				Where: &lyx.AExprEmpty{},
				TargetList: []lyx.Node{
					&lyx.AExprNConst{
						Value: false,
					},
				},
			},

			err: nil,
		},
	} {
		tmp, _, err := lyx.Parse(tt.query)

		assert.NoError(err, tt.query)

		assert.Equal(tt.exp, tmp[0], tt.query)
	}
}

func TestUpdateFrom(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query string
		exp   lyx.Node
		err   error
	}

	for _, tt := range []tcase{
		{
			query: `
			UPDATE 
				xx 
			set 
				ii = oi.ii, 
				ii_upd = current_timestamp 
			from (values (1, 1)) as oi (ii, id)
			where xx.id = oi.id;
			`,

			exp: &lyx.Update{
				TableRef: &lyx.RangeVar{
					SchemaName:   "",
					RelationName: "xx",
				},

				SetClause: []lyx.Node{
					&lyx.ResTarget{
						Name: "ii",
						Value: &lyx.ColumnRef{
							TableAlias: "oi",
							ColName:    "ii",
						},
					},
					&lyx.ResTarget{
						Name: "ii_upd",
						Value: &lyx.ColumnRef{
							ColName: "current_timestamp",
						},
					},
				},
				Where: &lyx.AExprOp{
					Left: &lyx.ColumnRef{
						TableAlias: "xx",
						ColName:    "id",
					},
					Right: &lyx.ColumnRef{
						TableAlias: "oi",
						ColName:    "id",
					},
					Op: "=",
				},
			},
			err: nil,
		},
	} {
		tmp, _, err := lyx.Parse(tt.query)

		assert.NoError(err, tt.query)

		assert.Equal(tt.exp, tmp[0], tt.query)
	}
}

func TestMiscCatalog(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query string
		exp   lyx.Node
		err   error
	}

	for _, tt := range []tcase{
		{
			query: `
			SELECT c.oid,
  n.nspname,
  c.relname
FROM pg_catalog.pg_class c
     LEFT JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
WHERE c.relname OPERATOR(pg_catalog.~) '^(z2)$' COLLATE pg_catalog.default
  AND pg_catalog.pg_table_is_visible(c.oid)
ORDER BY 2, 3;`,

			exp: &lyx.Select{
				FromClause: []lyx.FromClauseNode{
					&lyx.JoinExpr{
						Larg: &lyx.RangeVar{
							SchemaName:   "pg_catalog",
							RelationName: "pg_class",
							Alias:        "c",
						},
						Rarg: &lyx.RangeVar{
							SchemaName:   "pg_catalog",
							RelationName: "pg_namespace",
							Alias:        "n",
						},
						JoinQual: &lyx.AExprOp{
							Left: &lyx.ColumnRef{

								TableAlias: "n",
								ColName:    "oid",
							},
							Right: &lyx.ColumnRef{

								TableAlias: "c",
								ColName:    "relnamespace",
							},
							Op: "=",
						},
					},
				},
				TargetList: []lyx.Node{
					&lyx.ColumnRef{
						TableAlias: "c",
						ColName:    "oid",
					},

					&lyx.ColumnRef{

						TableAlias: "n",
						ColName:    "nspname",
					},

					&lyx.ColumnRef{
						TableAlias: "c",
						ColName:    "relname",
					},
				},
				Where: &lyx.AExprOp{
					Left: &lyx.ColumnRef{
						TableAlias: "c",
						ColName:    "relname",
					},
					Right: &lyx.FuncApplication{
						Name: "pg_table_is_visible",
						Args: []lyx.Node{
							&lyx.ColumnRef{
								TableAlias: "c",
								ColName:    "oid",
							},
						},
					},
					Op: "AND",
				},
				SortClause: []lyx.Node{
					&lyx.SortBy{
						Node: &lyx.AExprIConst{
							Value: 2,
						},
						SortbyDir: 2,
					},
					&lyx.SortBy{
						Node: &lyx.AExprIConst{
							Value: 3,
						},
						SortbyDir: 2,
					},
				},
			},
		},
		{
			query: `
			SELECT 
				c.relname, NULL::pg_catalog.text 
			FROM 
				pg_catalog.pg_class c 
			WHERE 
				c.relkind IN ('r', 'f', 'p')
			AND (c.relname) LIKE 'jop%' 
			AND pg_catalog.pg_table_is_visible(c.oid) 
			AND c.relnamespace <> (
				SELECT oid 
				FROM pg_catalog.pg_namespace 
				WHERE nspname = 'pg_catalog')
			UNION ALL
				SELECT 
					NULL::pg_catalog.text, n.nspname
				FROM pg_catalog.pg_namespace n
				WHERE n.nspname LIKE 'jop%'
				AND n.nspname NOT LIKE E'pg\\_%'
				LIMIT 1000`,
			exp: &lyx.Select{
				Limit: &lyx.SelectLimit{
					OffsetLoc: lyx.ParseLocUnknown,
					CountLoc:  489,
					LimitCount: &lyx.AExprIConst{
						Value: 1000,
					},
				},
				Op: "UNION",
				LArg: &lyx.Select{
					FromClause: []lyx.FromClauseNode{
						&lyx.RangeVar{
							SchemaName:   "pg_catalog",
							RelationName: "pg_class",
							Alias:        "c",
						},
					},
					Where: &lyx.AExprOp{
						Op: "AND",
						Left: &lyx.AExprOp{

							Left: &lyx.AExprOp{
								Left: &lyx.AExprIn{
									Expr: &lyx.ColumnRef{
										TableAlias: "c",
										ColName:    "relkind",
									},

									SubLink: &lyx.AExprList{
										List: []lyx.Node{
											&lyx.AExprSConst{Value: "r"},
											&lyx.AExprSConst{Value: "f"},
											&lyx.AExprSConst{Value: "p"},
										},
									},
									Op: "IN",
								},
								Right: &lyx.AExprOp{
									Left: &lyx.ColumnRef{
										TableAlias: "c",
										ColName:    "relname",
									},
									Right: &lyx.AExprSConst{
										Value: "jop%",
									},
									Op: "ILIKE",
								},
								Op: "AND",
							},
							Right: &lyx.FuncApplication{
								Name: "pg_table_is_visible",
								Args: []lyx.Node{
									&lyx.ColumnRef{
										TableAlias: "c",
										ColName:    "oid",
									},
								},
							},
							Op: "AND",
						},
						Right: &lyx.AExprOp{
							Left: &lyx.ColumnRef{
								TableAlias: "c",
								ColName:    "relnamespace",
							},
							Right: &lyx.SubLink{
								Type: lyx.ExprSubLink,
								SubSelect: &lyx.Select{
									FromClause: []lyx.FromClauseNode{
										&lyx.RangeVar{
											SchemaName:   "pg_catalog",
											RelationName: "pg_namespace",
										},
									},
									Where: &lyx.AExprOp{
										Left: &lyx.ColumnRef{
											ColName: "nspname",
										},
										Right: &lyx.AExprSConst{
											Value: "pg_catalog",
										},
										Op: "=",
									},

									TargetList: []lyx.Node{
										&lyx.ColumnRef{
											ColName: "oid",
										},
									},
								},
							},
							Op: "<>",
						},
					},

					TargetList: []lyx.Node{
						&lyx.ColumnRef{
							TableAlias: "c",
							ColName:    "relname",
						},

						&lyx.AExprNConst{},
					},
				},

				RArg: &lyx.Select{

					FromClause: []lyx.FromClauseNode{
						&lyx.RangeVar{
							SchemaName:   "pg_catalog",
							RelationName: "pg_namespace",
							Alias:        "n",
						},
					},

					Where: &lyx.AExprOp{
						Op: "AND",
						Left: &lyx.AExprOp{
							Left: &lyx.ColumnRef{
								TableAlias: "n",
								ColName:    "nspname"},
							Right: &lyx.AExprSConst{
								Value: "jop%",
							},
							Op: "ILIKE",
						},
						Right: &lyx.AExprOp{
							Left: &lyx.ColumnRef{
								TableAlias: "n",
								ColName:    "nspname"},

							Op: "NOT LIKE",
						},
					},
					TargetList: []lyx.Node{
						&lyx.AExprNConst{},
						&lyx.ColumnRef{
							TableAlias: "n",
							ColName:    "nspname",
						},
					},
				},
			},
		},
		{
			query: `
			SELECT
				c.relname
			FROM pg_catalog.pg_class c
			WHERE
				c.relkind IN ('r', 'p')
			AND
				(c.relname) LIKE 'tt%'`,

			exp: &lyx.Select{
				FromClause: []lyx.FromClauseNode{
					&lyx.RangeVar{
						SchemaName:   "pg_catalog",
						RelationName: "pg_class",
						Alias:        "c",
					},
				},
				Where: &lyx.AExprOp{
					Left: &lyx.AExprIn{
						Expr: &lyx.ColumnRef{
							TableAlias: "c",
							ColName:    "relkind",
						},

						SubLink: &lyx.AExprList{
							List: []lyx.Node{
								&lyx.AExprSConst{Value: "r"},
								&lyx.AExprSConst{Value: "p"},
							},
						},
						Op: "IN",
					},
					Right: &lyx.AExprOp{
						Left: &lyx.ColumnRef{
							TableAlias: "c",
							ColName:    "relname",
						},
						Right: &lyx.AExprSConst{
							Value: "tt%",
						},
						Op: "ILIKE",
					},
					Op: "AND",
				},
				TargetList: []lyx.Node{
					&lyx.ColumnRef{
						TableAlias: "c",
						ColName:    "relname",
					},
				},
			},
			err: nil,
		},
	} {
		tmp, _, err := lyx.Parse(tt.query)

		assert.NoError(err, tt.query)

		assert.Equal(tt.exp, tmp[0], tt.query)
	}
}

func TestWindowFunc(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query string
		exp   lyx.Node
		err   error
	}

	for _, tt := range []tcase{
		{
			query: `select row_number() OVER (partition by  i) from zzz;`,
			exp: &lyx.Select{
				FromClause: []lyx.FromClauseNode{
					&lyx.RangeVar{
						RelationName: "zzz",
					},
				},
				TargetList: []lyx.Node{
					&lyx.FuncApplication{
						Name: "row_number",
						Over: &lyx.WindowDef{
							PartitionClause: []lyx.Node{
								&lyx.ColumnRef{ColName: "i"},
							},
						},
					},
				},
				Where: &lyx.AExprEmpty{},
			},
		},
		{
			query: `select sum(i) OVER w from zzz;`,
			exp: &lyx.Select{
				FromClause: []lyx.FromClauseNode{
					&lyx.RangeVar{
						RelationName: "zzz",
					},
				},
				TargetList: []lyx.Node{
					&lyx.FuncApplication{
						Name: "sum",
						Args: []lyx.Node{
							&lyx.ColumnRef{
								ColName: "i",
							},
						},
						Over: &lyx.WindowDef{
							Name: "w",
						},
					},
				},
				Where: &lyx.AExprEmpty{},
			},
		},
	} {
		tmp, _, err := lyx.Parse(tt.query)

		assert.NoError(err, tt.query)

		assert.Equal(tt.exp, tmp[0], tt.query)
	}
}

func TestError(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query  string
		errpos int
	}

	for _, tt := range []tcase{
		{
			query:  `select table;`,
			errpos: 7,
		},
	} {
		_, errpos, err := lyx.Parse(tt.query)
		assert.Error(err, tt.query)
		assert.Equal(tt.errpos, errpos, tt.query)
	}
}

func TestJSONTypeCast(t *testing.T) {
	_, _, err := lyx.Parse(`SELECT CAST(payload AS JSON) FROM events`)
	assert.NoError(t, err)
}

func TestForKeyShare(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query string
		exp   lyx.Node
		err   error
	}

	for _, tt := range []tcase{
		{
			query: `
			select * from x for no key update`,
			exp: &lyx.Select{
				LockingClause: []lyx.Node{&lyx.LockingClause{Strength: lyx.LCS_FORNOKEYUPDATE}},
				TargetList: []lyx.Node{
					&lyx.AExprEmpty{},
				},
				Where: &lyx.AExprEmpty{},
				FromClause: []lyx.FromClauseNode{
					&lyx.RangeVar{
						RelationName: "x",
					},
				},
			},
		},
		{
			query: `SELECT * FROM x LIMIT 1 FOR KEY SHARE OF x NOWAIT`,
			exp: &lyx.Select{
				TargetList: []lyx.Node{&lyx.AExprEmpty{}},
				Where:      &lyx.AExprEmpty{},
				FromClause: []lyx.FromClauseNode{&lyx.RangeVar{RelationName: "x"}},
				Limit: &lyx.SelectLimit{
					CountLoc:   16,
					OffsetLoc:  lyx.ParseLocUnknown,
					LimitCount: &lyx.AExprIConst{Value: 1},
				},
				LockingClause: []lyx.Node{&lyx.LockingClause{
					Strength:   lyx.LCS_FORKEYSHARE,
					LockedRels: []lyx.FromClauseNode{&lyx.RangeVar{RelationName: "x"}},
					WaitPolicy: lyx.LockWaitError,
				}},
			},
		},
	} {
		tmp, _, err := lyx.Parse(tt.query)

		assert.NoError(err, tt.query)

		assert.Equal(tt.exp, tmp[0], tt.query)
	}
}

func TestFetchFirst(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query string
		exp   lyx.Node
		err   error
	}

	for _, tt := range []tcase{
		{
			query: `
			select 1 from tab  where (sst = 'ACTIVE') order by tab.id asc fetch first 20 rows only`,
			exp: &lyx.Select{
				Limit: &lyx.SelectLimit{
					LimitCount: &lyx.AExprIConst{Value: 20},
					OffsetLoc:  lyx.ParseLocUnknown,
					CountLoc:   66,
				},
				FromClause: []lyx.FromClauseNode{
					&lyx.RangeVar{
						RelationName: "tab",
					},
				},
				TargetList: []lyx.Node{
					&lyx.AExprIConst{
						Value: 1,
					},
				},
				Where: &lyx.AExprOp{
					Left: &lyx.ColumnRef{
						ColName: "sst",
					},
					Right: &lyx.AExprSConst{
						Value: "ACTIVE",
					},
					Op: "=",
				},
				SortClause: []lyx.Node{
					&lyx.SortBy{
						Node: &lyx.ColumnRef{
							TableAlias: "tab",
							ColName:    "id",
						},
					},
				},
			},
		},
	} {
		tmp, _, err := lyx.Parse(tt.query)

		assert.NoError(err, tt.query)
		assert.NotNil(tmp, tt.query)

		if len(tmp) > 0 {
			assert.Equal(tt.exp, tmp[0], tt.query)
		}
	}

}

func TestFetchLimit(t *testing.T) {
	for _, tt := range []struct {
		query  string
		count  lyx.Node
		offset lyx.Node
		option lyx.LimitOption
	}{
		{
			query:  "SELECT 1 OFFSET 3 ROWS FETCH NEXT ROW ONLY",
			count:  &lyx.AExprIConst{Value: 1},
			offset: &lyx.AExprIConst{Value: 3},
		},
		{
			query:  "SELECT 1 ORDER BY 1 FETCH FIRST 2 ROWS WITH TIES OFFSET 3",
			count:  &lyx.AExprIConst{Value: 2},
			offset: &lyx.AExprIConst{Value: 3},
			option: lyx.LIMIT_OPTION_WITH_TIES,
		},
		{
			query:  "SELECT 1 ORDER BY 1 FETCH NEXT ROW WITH TIES",
			count:  &lyx.AExprIConst{Value: 1},
			option: lyx.LIMIT_OPTION_WITH_TIES,
		},
		{
			query: "SELECT 1 FETCH FIRST $1 ROWS ONLY",
			count: &lyx.ParamRef{Number: 1},
		},
		{
			query: "SELECT 1 FETCH FIRST +2 ROWS ONLY",
			count: &lyx.AExprIConst{Value: 2},
		},
		{
			query: "SELECT 1 FETCH FIRST -2 ROWS ONLY",
			count: &lyx.AExprIConst{Value: -2},
		},
	} {
		t.Run(tt.query, func(t *testing.T) {
			stmts, _, err := lyx.Parse(tt.query)
			if !assert.NoError(t, err) {
				return
			}
			assert.Equal(t, &lyx.SelectLimit{
				LimitCount:  tt.count,
				LimitOffset: tt.offset,
				LimitOption: tt.option,
				CountLoc:    strings.Index(tt.query, "FETCH"),
				OffsetLoc:   strings.Index(tt.query, "OFFSET"),
			}, stmts[0].(*lyx.Select).Limit)
		})
	}
}

func Test1c(t *testing.T) {

	assert := assert.New(t)

	type tcase struct {
		query string
		exp   lyx.Node
		err   error
	}

	for _, tt := range []tcase{
		{
			query: `SELECT T1._LineNo, T1._Correspond, T1._KindRRef, T1._Value_TYPE, T1._Value_RTRef, T1._Value_RRRef FROM _AccRgED38493 T1 WHERE ((T1._Fld2331 = CAST(0 AS NUMERIC))) AND (T1._RecorderTRef = '\\000\\000\\003\\361'::bytea AND T1._RecorderRRef = '\\243\\035\\024\\332\\351\\261\\232H\\021\\346\\036\\227,\\307\\257\\343'::bytea AND (T1._Correspond IN (CAST(0 AS NUMERIC), CAST(1 AS NUMERIC)))) ORDER BY T1._LineNo, T1._Correspond`,
			err:   nil,
		},
		{
			query: `
			INSERT INTO pg_temp.tt14 (_Q_000_F_000RRef, _Q_000_F_001RRef,
				_Q_000_F_002_TYPE, _Q_000_F_002_RTRef, _Q_000_F_002_RRRef, _Q_000_F_003_TYPE,
				_Q_000_F_003_RTRef, _Q_000_F_003_RRRef, _Q_000_F_004_TYPE, _Q_000_F_004_RTRef,
				_Q_000_F_004_RRRef, _Q_000_F_005RRef, _Q_000_F_006RRef, _Q_000_F_007,
				_Q_000_F_008, _Q_000_F_009, _Q_000_F_010, _Q_000_F_011, _Q_000_F_012) SELECT
				T1.AccountRRef, T1.Fld38459RRef, T1.Value1_TYPE, T1.Value1_RTRef,
				T1.Value1_RRRef, T1.Value2_TYPE, T1.Value2_RTRef, T1.Value2_RRRef,
				T1.Value3_TYPE, T1.Value3_RTRef, T1.Value3_RRRef,
				'\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\
				\\000\\\\000\\\\000\\\\000\\\\000'::bytea, T1.Fld38457RRef,
				T1.Fld38462BalanceDt_, T1.Fld38462BalanceDt_, T1.Fld38460BalanceDt_,
				T1.Fld38463BalanceDt_, T1.Fld38464BalanceDt_, T1.Fld38465BalanceDt_ FROM
				(SELECT T2.AccountRRef AS AccountRRef, T2.Fld38459RRef AS Fld38459RRef,
				T2.Value1_TYPE AS Value1_TYPE, T2.Value1_RTRef AS Value1_RTRef, T2.Value1_RRRef
				AS Value1_RRRef, T2.Value2_TYPE AS Value2_TYPE, T2.Value2_RTRef AS
				Value2_RTRef, T2.Value2_RRRef AS Value2_RRRef, T2.Value3_TYPE AS Value3_TYPE,
				T2.Value3_RTRef AS Value3_RTRef, T2.Value3_RRRef AS Value3_RRRef,
				T2.Fld38457RRef AS Fld38457RRef, CASE WHEN SUM(T2.Fld38460Balance_) IS NULL
				THEN CAST(0 AS NUMERIC) WHEN MAX(T11._Kind) = CAST(0 AS NUMERIC) OR
				MAX(T11._Kind) = CAST(2 AS NUMERIC) AND SUM(T2.Fld38460Balance_) > CAST(0 AS
				NUMERIC) THEN SUM(T2.Fld38460Balance_) ELSE CAST(0 AS NUMERIC) END AS
				Fld38460BalanceDt_, CASE WHEN SUM(T2.Fld38462Balance_) IS NULL THEN CAST(0 AS
				NUMERIC) WHEN MAX(T11._Kind) = CAST(0 AS NUMERIC) OR MAX(T11._Kind) = CAST(2 AS
				NUMERIC) AND SUM(T2.Fld38462Balance_) > CAST(0 AS NUMERIC) THEN
				SUM(T2.Fld38462Balance_) ELSE CAST(0 AS NUMERIC) END AS Fld38462BalanceDt_,
				CASE WHEN SUM(T2.Fld38463Balance_) IS NULL THEN CAST(0 AS NUMERIC) WHEN
				MAX(T11._Kind) = CAST(0 AS NUMERIC) OR MAX(T11._Kind) = CAST(2 AS NUMERIC) AND
				SUM(T2.Fld38463Balance_) > CAST(0 AS NUMERIC) THEN SUM(T2.Fld38463Balance_)
				ELSE CAST(0 AS NUMERIC) END AS Fld38463BalanceDt_, CASE WHEN
				SUM(T2.Fld38465Balance_) IS NULL THEN CAST(0 AS NUMERIC) WHEN MAX(T11._Kind) =
				CAST(0 AS NUMERIC) OR MAX(T11._Kind) = CAST(2 AS NUMERIC) AND
				SUM(T2.Fld38465Balance_) > CAST(0 AS NUMERIC) THEN SUM(T2.Fld38465Balance_)
				ELSE CAST(0 AS NUMERIC) END AS Fld38465BalanceDt_, CASE WHEN
				SUM(T2.Fld38464Balance_) IS NULL THEN CAST(0 AS NUMERIC) WHEN MAX(T11._Kind) =
				CAST(0 AS NUMERIC) OR MAX(T11._Kind) = CAST(2 AS NUMERIC) AND
				SUM(T2.Fld38464Balance_) > CAST(0 AS NUMERIC) THEN SUM(T2.Fld38464Balance_)
				ELSE CAST(0 AS NUMERIC) END AS Fld38464BalanceDt_, MAX(T11._Kind) AS AccKind_
				FROM (SELECT T3._AccountRRef AS AccountRRef, T3._Fld38459RRef AS Fld38459RRef,
				T3._Value1_TYPE AS Value1_TYPE, T3._Value1_RTRef AS Value1_RTRef,
				T3._Value1_RRRef AS Value1_RRRef, T3._Value2_TYPE AS Value2_TYPE,
				T3._Value2_RTRef AS Value2_RTRef, T3._Value2_RRRef AS Value2_RRRef,
				T3._Value3_TYPE AS Value3_TYPE, T3._Value3_RTRef AS Value3_RTRef,
				T3._Value3_RRRef AS Value3_RRRef, T3._Fld38457RRef AS Fld38457RRef,
				T3._Fld38460 AS Fld38460Balance_, T3._Fld38462 AS Fld38462Balance_,
				T3._Fld38463 AS Fld38463Balance_, T3._Fld38465 AS Fld38465Balance_,
				T3._Fld38464 AS Fld38464Balance_ FROM _AccRgAT338491 T3 INNER JOIN pg_temp.tt13
				T4 ON T4._IDRRef = T3._AccountRRef AND T4._LineNo1 = CAST(1 AS NUMERIC) AND
				T4._LineNo2 = CAST(2 AS NUMERIC) AND T4._LineNo3 = CAST(3 AS NUMERIC) AND
				T4._Cnt = CAST(3 AS NUMERIC) WHERE ((T3._Fld2331 = CAST(0 AS NUMERIC))) AND
				(((COALESCE(T3._Fld38459RRef,'\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\
				\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000'::bytea) =
				'\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\
				\\000\\\\000\\\\000\\\\000\\\\000'::bytea) AND (T3._Value1_TYPE =
				'\\\\010'::bytea AND T3._Value1_RTRef = '\\\\000\\\\000\\\\001['::bytea AND
				T3._Value1_RRRef IN
				('\\\\243\\\\035\\\\024\\\\332\\\\351\\\\261\\\\232H\\\\021\\\\346\\\\035\\\\317
				+^^\\\\251'::bytea)) AND (T3._Value3_TYPE = '\\\\010'::bytea AND
				T3._Value3_RTRef = '\\\\000\\\\000\\\\0025'::bytea AND T3._Value3_RRRef IN
				('\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\302=\\\\
				343\\\\334'::bytea)) AND (T3._Fld38457RRef =
				'\\\\243\\\\035\\\\024\\\\332\\\\351\\\\261\\\\232H\\\\021\\\\346\\\\034\\\\332\
				\\\251\\\\350\\\\264\\\\011'::bytea)) AND T3._Period = '2025-02-01
				00:00:00'::timestamp AND (T3._Fld38460 <> CAST(0 AS NUMERIC) OR T3._Fld38462 <>
				CAST(0 AS NUMERIC) OR T3._Fld38463 <> CAST(0 AS NUMERIC) OR T3._Fld38465 <>
				CAST(0 AS NUMERIC) OR T3._Fld38464 <> CAST(0 AS NUMERIC))) UNION ALL SELECT
				T5._AccountDtRRef AS AccountRRef, T5._Fld38459DtRRef AS Fld38459RRef,
				T6._Value_TYPE AS Value1_TYPE, T6._Value_RTRef AS Value1_RTRef, T6._Value_RRRef
				AS Value1_RRRef, CASE WHEN T5._KindDt1RRef =
				'\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\37
				3(\\\\227'::bytea THEN T5._ValueDt1_TYPE WHEN T5._KindDt2RRef =
				'\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\37
				3(\\\\227'::bytea THEN T5._ValueDt2_TYPE WHEN T5._KindDt3RRef =
				'\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\37
				3(\\\\227'::bytea THEN T5._ValueDt3_TYPE ELSE CAST(NULL AS BYTEA) END AS
				Value2_TYPE, CASE WHEN T5._KindDt1RRef =
				'\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\37
				3(\\\\227'::bytea THEN T5._ValueDt1_RTRef WHEN T5._KindDt2RRef =
				'\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\37
				3(\\\\227'::bytea THEN T5._ValueDt2_RTRef WHEN T5._KindDt3RRef =
				'\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\37
				3(\\\\227'::bytea THEN T5._ValueDt3_RTRef ELSE CASE WHEN CAST(NULL AS BYTEA) IS
				NOT NULL THEN '\\\\000\\\\000\\\\000\\\\000'::bytea END END AS Value2_RTRef,
				CASE WHEN T5._KindDt1RRef =
				'\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\37
				3(\\\\227'::bytea THEN T5._ValueDt1_RRRef WHEN T5._KindDt2RRef =
				'\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\37
				3(\\\\227'::bytea THEN T5._ValueDt2_RRRef WHEN T5._KindDt3RRef =
				'\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\37
				3(\\\\227'::bytea THEN T5._ValueDt3_RRRef ELSE CASE WHEN CAST(NULL AS BYTEA) IS
				NOT NULL THEN
				'\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\
				\\000\\\\000\\\\000\\\\000\\\\000'::bytea END END AS Value2_RRRef,
				T7._Value_TYPE AS Value3_TYPE, T7._Value_RTRef AS Value3_RTRef, T7._Value_RRRef
				AS Value3_RRRef, T5._Fld38457RRef AS Fld38457RRef, CAST(-T5._Fld38460 AS
				NUMERIC(21, 2)) AS Fld38460Balance_, CAST(-T5._Fld38462Dt AS NUMERIC(21, 3)) AS
				Fld38462Balance_, CAST(-T5._Fld38463Dt AS NUMERIC(21, 2)) AS Fld38463Balance_,
				CAST(-T5._Fld38465Dt AS NUMERIC(21, 2)) AS Fld38465Balance_,
				CAST(-T5._Fld38464Dt AS NUMERIC(21, 2)) AS Fld38464Balance_ FROM _AccRg38456 T5
				INNER JOIN _AccRgED38493 T6 ON T6._RecorderTRef = T5._RecorderTRef AND
				T6._RecorderRRef = T5._RecorderRRef AND T6._LineNo = T5._LineNo AND T6._Period
				= T5._Period AND T6._PeriodAdjustment = T5._PeriodAdjustment AND T6._Correspond
				= CAST(0 AS NUMERIC) AND T6._KindRRef =
				'\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\37
				3(\\\\220'::bytea AND (T6._Period >= '2025-01-13 12:00:00'::timestamp AND NOT
				((T6._Period = '2025-01-13 12:00:00'::timestamp AND T6._PeriodAdjustment <
				CAST(0 AS NUMERIC))) AND NOT ((T6._Period = '2025-01-13 12:00:00'::timestamp
				AND T6._PeriodAdjustment = CAST(0 AS NUMERIC) AND (T6._RecorderTRef <
				'\\\\000\\\\000\\\\003\\\\361'::bytea OR T6._RecorderTRef =
				'\\\\000\\\\000\\\\003\\\\361'::bytea AND T6._RecorderRRef <
				'\\\\243\\\\035\\\\024\\\\332\\\\351\\\\261\\\\232H\\\\021\\\\346\\\\036\\\\227,
				\\\\307\\\\257\\\\372'::bytea)))) AND (T6._Period <= '2025-02-01
				00:00:00'::timestamp AND NOT ((T6._Period = '2025-02-01 00:00:00'::timestamp
				AND T6._PeriodAdjustment >= CAST(0 AS NUMERIC)))) INNER JOIN _AccRgED38493 T7
				ON T7._RecorderTRef = T5._RecorderTRef AND T7._RecorderRRef = T5._RecorderRRef
				AND T7._LineNo = T5._LineNo AND T7._Period = T5._Period AND
				T7._PeriodAdjustment = T5._PeriodAdjustment AND T7._Correspond = CAST(0 AS
				NUMERIC) AND T7._KindRRef =
				'\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\37
				3(\\\\241'::bytea AND (T7._Period >= '2025-01-13 12:00:00'::timestamp AND NOT
				((T7._Period = '2025-01-13 12:00:00'::timestamp AND T7._PeriodAdjustment <
				CAST(0 AS NUMERIC))) AND NOT ((T7._Period = '2025-01-13 12:00:00'::timestamp
				AND T7._PeriodAdjustment = CAST(0 AS NUMERIC) AND (T7._RecorderTRef <
				'\\\\000\\\\000\\\\003\\\\361'::bytea OR T7._RecorderTRef =
				'\\\\000\\\\000\\\\003\\\\361'::bytea AND T7._RecorderRRef <
				'\\\\243\\\\035\\\\024\\\\332\\\\351\\\\261\\\\232H\\\\021\\\\346\\\\036\\\\227,
				\\\\307\\\\257\\\\372'::bytea)))) AND (T7._Period <= '2025-02-01
				00:00:00'::timestamp AND NOT ((T7._Period = '2025-02-01 00:00:00'::timestamp
				AND T7._PeriodAdjustment >= CAST(0 AS NUMERIC)))) WHERE ((((T5._Fld2331 =
				CAST(0 AS NUMERIC))) AND (T6._Fld2331 = CAST(0 AS NUMERIC))) AND (T7._Fld2331 =
				CAST(0 AS NUMERIC))) AND (T5._Active = TRUE AND T5._AccountDtRRef <>
				'\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\
				\\000\\\\000\\\\000\\\\000\\\\000'::bytea AND ((T5._AccountDtRRef IN
				('\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\227\\\\2
				01\\\\263\\\\300'::bytea))) AND
				((COALESCE(T5._Fld38459DtRRef,'\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000
				\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000'::bytea) =
				'\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\
				\\000\\\\000\\\\000\\\\000\\\\000'::bytea) AND (T6._Value_TYPE =
				'\\\\010'::bytea AND T6._Value_RTRef = '\\\\000\\\\000\\\\001['::bytea AND
				T6._Value_RRRef IN
				('\\\\243\\\\035\\\\024\\\\332\\\\351\\\\261\\\\232H\\\\021\\\\346\\\\035\\\\317
				+^^\\\\251'::bytea)) AND (T7._Value_TYPE = '\\\\010'::bytea AND T7._Value_RTRef
				= '\\\\000\\\\000\\\\0025'::bytea AND T7._Value_RRRef IN
				('\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\302=\\\\
				343\\\\334'::bytea)) AND (T5._Fld38457RRef =
				'\\\\243\\\\035\\\\024\\\\332\\\\351\\\\261\\\\232H\\\\021\\\\346\\\\034\\\\332\
				\\\251\\\\350\\\\264\\\\011'::bytea)) AND (T5._Period >= '2025-01-13
				12:00:00'::timestamp AND NOT ((T5._Period = '2025-01-13 12:00:00'::timestamp
				AND T5._PeriodAdjustment < CAST(0 AS NUMERIC))) AND NOT ((T5._Period =
				'2025-01-13 12:00:00'::timestamp AND T5._PeriodAdjustment = CAST(0 AS NUMERIC)
				AND (T5._RecorderTRef < '\\\\000\\\\000\\\\003\\\\361'::bytea OR
				T5._RecorderTRef = '\\\\000\\\\000\\\\003\\\\361'::bytea AND T5._RecorderRRef <
				'\\\\243\\\\035\\\\024\\\\332\\\\351\\\\261\\\\232H\\\\021\\\\346\\\\036\\\\227,
				\\\\307\\\\257\\\\372'::bytea)))) AND (T5._Period <= '2025-02-01
				00:00:00'::timestamp AND NOT ((T5._Period = '2025-02-01 00:00:00'::timestamp
				AND T5._PeriodAdjustment >= CAST(0 AS NUMERIC)))) AND CASE WHEN T5._KindDt1RRef
				=
				'\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\37
				3(\\\\227'::bytea THEN T5._ValueDt1_TYPE WHEN T5._KindDt2RRef =
				'\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\37
				3(\\\\227'::bytea THEN T5._ValueDt2_TYPE WHEN T5._KindDt3RRef =
				'\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\37
				3(\\\\227'::bytea THEN T5._ValueDt3_TYPE ELSE CAST(NULL AS BYTEA) END IS NOT
				NULL AND CASE WHEN T5._KindDt1RRef =
				'\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\37
				3(\\\\227'::bytea THEN T5._ValueDt1_RTRef WHEN T5._KindDt2RRef =
				'\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\37
				3(\\\\227'::bytea THEN T5._ValueDt2_RTRef WHEN T5._KindDt3RRef =
				'\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\37
				3(\\\\227'::bytea THEN T5._ValueDt3_RTRef ELSE CAST(NULL AS BYTEA) END IS NOT
				NULL AND CASE WHEN T5._KindDt1RRef =
				'\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\37
				3(\\\\227'::bytea THEN T5._ValueDt1_RRRef WHEN T5._KindDt2RRef =
				'\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\37
				3(\\\\227'::bytea THEN T5._ValueDt2_RRRef WHEN T5._KindDt3RRef =
				'\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\37
				3(\\\\227'::bytea THEN T5._ValueDt3_RRRef ELSE CAST(NULL AS BYTEA) END IS NOT
				NULL) UNION ALL SELECT T8._AccountCtRRef AS AccountRRef, T8._Fld38459CtRRef AS
				Fld38459RRef, T9._Value_TYPE AS Value1_TYPE, T9._Value_RTRef AS Value1_RTRef,
				T9._Value_RRRef AS Value1_RRRef, CASE WHEN T8._KindCt1RRef =
				'\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\37
				3(\\\\227'::bytea THEN T8._ValueCt1_TYPE WHEN T8._KindCt2RRef =
				'\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\37
				3(\\\\227'::bytea THEN T8._ValueCt2_TYPE WHEN T8._KindCt3RRef =
				'\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\37
				3(\\\\227'::bytea THEN T8._ValueCt3_TYPE ELSE CAST(NULL AS BYTEA) END AS
				Value2_TYPE, CASE WHEN T8._KindCt1RRef =
				'\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\37
				3(\\\\227'::bytea THEN T8._ValueCt1_RTRef WHEN T8._KindCt2RRef =
				'\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\37
				3(\\\\227'::bytea THEN T8._ValueCt2_RTRef WHEN T8._KindCt3RRef =
				'\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\37
				3(\\\\227'::bytea THEN T8._ValueCt3_RTRef ELSE CASE WHEN CAST(NULL AS BYTEA) IS
				NOT NULL THEN '\\\\000\\\\000\\\\000\\\\000'::bytea END END AS Value2_RTRef,
				CASE WHEN T8._KindCt1RRef =
				'\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\37
				3(\\\\227'::bytea THEN T8._ValueCt1_RRRef WHEN T8._KindCt2RRef =
				'\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\37
				3(\\\\227'::bytea THEN T8._ValueCt2_RRRef WHEN T8._KindCt3RRef =
				'\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\37
				3(\\\\227'::bytea THEN T8._ValueCt3_RRRef ELSE CASE WHEN CAST(NULL AS BYTEA) IS
				NOT NULL THEN
				'\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\
				\\000\\\\000\\\\000\\\\000\\\\000'::bytea END END AS Value2_RRRef,
				T10._Value_TYPE AS Value3_TYPE, T10._Value_RTRef AS Value3_RTRef,
				T10._Value_RRRef AS Value3_RRRef, T8._Fld38457RRef AS Fld38457RRef,
				CAST(T8._Fld38460 AS NUMERIC(21, 2)) AS Fld38460Balance_, CAST(T8._Fld38462Ct
				AS NUMERIC(21, 3)) AS Fld38462Balance_, CAST(T8._Fld38463Ct AS NUMERIC(21, 2))
				AS Fld38463Balance_, CAST(T8._Fld38465Ct AS NUMERIC(21, 2)) AS
				Fld38465Balance_, CAST(T8._Fld38464Ct AS NUMERIC(21, 2)) AS Fld38464Balance_
				FROM _AccRg38456 T8 INNER JOIN _AccRgED38493 T9 ON T9._RecorderTRef =
				T8._RecorderTRef AND T9._RecorderRRef = T8._RecorderRRef AND T9._LineNo =
				T8._LineNo AND T9._Period = T8._Period AND T9._PeriodAdjustment =
				T8._PeriodAdjustment AND T9._Correspond = CAST(1 AS NUMERIC) AND T9._KindRRef =
				'\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\37
				3(\\\\220'::bytea AND (T9._Period >= '2025-01-13 12:00:00'::timestamp AND NOT
				((T9._Period = '2025-01-13 12:00:00'::timestamp AND T9._PeriodAdjustment <
				CAST(0 AS NUMERIC))) AND NOT ((T9._Period = '2025-01-13 12:00:00'::timestamp
				AND T9._PeriodAdjustment = CAST(0 AS NUMERIC) AND (T9._RecorderTRef <
				'\\\\000\\\\000\\\\003\\\\361'::bytea OR T9._RecorderTRef =
				'\\\\000\\\\000\\\\003\\\\361'::bytea AND T9._RecorderRRef <
				'\\\\243\\\\035\\\\024\\\\332\\\\351\\\\261\\\\232H\\\\021\\\\346\\\\036\\\\227,
				\\\\307\\\\257\\\\372'::bytea)))) AND (T9._Period <= '2025-02-01
				00:00:00'::timestamp AND NOT ((T9._Period = '2025-02-01 00:00:00'::timestamp
				AND T9._PeriodAdjustment >= CAST(0 AS NUMERIC)))) INNER JOIN _AccRgED38493 T10
				ON T10._RecorderTRef = T8._RecorderTRef AND T10._RecorderRRef =
				T8._RecorderRRef AND T10._LineNo = T8._LineNo AND T10._Period = T8._Period AND
				T10._PeriodAdjustment = T8._PeriodAdjustment AND T10._Correspond = CAST(1 AS
				NUMERIC) AND T10._KindRRef =
				'\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\37
				3(\\\\241'::bytea AND (T10._Period >= '2025-01-13 12:00:00'::timestamp AND NOT
				((T10._Period = '2025-01-13 12:00:00'::timestamp AND T10._PeriodAdjustment <
				CAST(0 AS NUMERIC))) AND NOT ((T10._Period = '2025-01-13 12:00:00'::timestamp
				AND T10._PeriodAdjustment = CAST(0 AS NUMERIC) AND (T10._RecorderTRef <
				'\\\\000\\\\000\\\\003\\\\361'::bytea OR T10._RecorderTRef =
				'\\\\000\\\\000\\\\003\\\\361'::bytea AND T10._RecorderRRef <
				'\\\\243\\\\035\\\\024\\\\332\\\\351\\\\261\\\\232H\\\\021\\\\346\\\\036\\\\227,
				\\\\307\\\\257\\\\372'::bytea)))) AND (T10._Period <= '2025-02-01
				00:00:00'::timestamp AND NOT ((T10._Period = '2025-02-01 00:00:00'::timestamp
				AND T10._PeriodAdjustment >= CAST(0 AS NUMERIC)))) WHERE ((((T8._Fld2331 =
				CAST(0 AS NUMERIC))) AND (T9._Fld2331 = CAST(0 AS NUMERIC))) AND (T10._Fld2331
				= CAST(0 AS NUMERIC))) AND (T8._Active = TRUE AND T8._AccountCtRRef <>
				'\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\
				\\000\\\\000\\\\000\\\\000\\\\000'::bytea AND ((T8._AccountCtRRef IN
				('\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\227\\\\2
				01\\\\263\\\\300'::bytea))) AND
				((COALESCE(T8._Fld38459CtRRef,'\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000
				\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000'::bytea) =
				'\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\
				\\000\\\\000\\\\000\\\\000\\\\000'::bytea) AND (T9._Value_TYPE =
				'\\\\010'::bytea AND T9._Value_RTRef = '\\\\000\\\\000\\\\001['::bytea AND
				T9._Value_RRRef IN
				('\\\\243\\\\035\\\\024\\\\332\\\\351\\\\261\\\\232H\\\\021\\\\346\\\\035\\\\317
				+^^\\\\251'::bytea)) AND (T10._Value_TYPE = '\\\\010'::bytea AND
				T10._Value_RTRef = '\\\\000\\\\000\\\\0025'::bytea AND T10._Value_RRRef IN
				('\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\302=\\\\
				343\\\\334'::bytea)) AND (T8._Fld38457RRef =
				'\\\\243\\\\035\\\\024\\\\332\\\\351\\\\261\\\\232H\\\\021\\\\346\\\\034\\\\332\
				\\\251\\\\350\\\\264\\\\011'::bytea)) AND (T8._Period >= '2025-01-13
				12:00:00'::timestamp AND NOT ((T8._Period = '2025-01-13 12:00:00'::timestamp
				AND T8._PeriodAdjustment < CAST(0 AS NUMERIC))) AND NOT ((T8._Period =
				'2025-01-13 12:00:00'::timestamp AND T8._PeriodAdjustment = CAST(0 AS NUMERIC)
				AND (T8._RecorderTRef < '\\\\000\\\\000\\\\003\\\\361'::bytea OR
				T8._RecorderTRef = '\\\\000\\\\000\\\\003\\\\361'::bytea AND T8._RecorderRRef <
				'\\\\243\\\\035\\\\024\\\\332\\\\351\\\\261\\\\232H\\\\021\\\\346\\\\036\\\\227,
				\\\\307\\\\257\\\\372'::bytea)))) AND (T8._Period <= '2025-02-01
				00:00:00'::timestamp AND NOT ((T8._Period = '2025-02-01 00:00:00'::timestamp
				AND T8._PeriodAdjustment >= CAST(0 AS NUMERIC)))) AND CASE WHEN T8._KindCt1RRef
				=
				'\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\37
				3(\\\\227'::bytea THEN T8._ValueCt1_TYPE WHEN T8._KindCt2RRef =
				'\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\37
				3(\\\\227'::bytea THEN T8._ValueCt2_TYPE WHEN T8._KindCt3RRef =
				'\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\37
				3(\\\\227'::bytea THEN T8._ValueCt3_TYPE ELSE CAST(NULL AS BYTEA) END IS NOT
				NULL AND CASE WHEN T8._KindCt1RRef =
				'\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\37
				3(\\\\227'::bytea THEN T8._ValueCt1_RTRef WHEN T8._KindCt2RRef =
				'\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\37
				3(\\\\227'::bytea THEN T8._ValueCt2_RTRef WHEN T8._KindCt3RRef =
				'\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\37
				3(\\\\227'::bytea THEN T8._ValueCt3_RTRef ELSE CAST(NULL AS BYTEA) END IS NOT
				NULL AND CASE WHEN T8._KindCt1RRef =
				'\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\37
				3(\\\\227'::bytea THEN T8._ValueCt1_RRRef WHEN T8._KindCt2RRef =
				'\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\37
				3(\\\\227'::bytea THEN T8._ValueCt2_RRRef WHEN T8._KindCt3RRef =
				'\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\37
				3(\\\\227'::bytea THEN T8._ValueCt3_RRRef ELSE CAST(NULL AS BYTEA) END IS NOT
				NULL)) T2 INNER JOIN _Acc69 T11 ON T11._IDRRef = T2.AccountRRef WHERE
				(T11._Fld2331 = CAST(0 AS NUMERIC)) GROUP BY T2.AccountRRef, T2.Fld38459RRef,
				T2.Value1_TYPE, T2.Value1_RTRef, T2.Value1_RRRef, T2.Value2_TYPE,
				T2.Value2_RTRef, T2.Value2_RRRef, T2.Value3_TYPE, T2.Value3_RTRef,
				T2.Value3_RRRef, T2.Fld38457RRef HAVING (CASE WHEN SUM(T2.Fld38460Balance_) IS
				NULL THEN CAST(0 AS NUMERIC) WHEN MAX(T11._Kind) = CAST(0 AS NUMERIC) OR
				MAX(T11._Kind) = CAST(2 AS NUMERIC) AND SUM(T2.Fld38460Balance_) > CAST(0 AS
				NUMERIC) THEN SUM(T2.Fld38460Balance_) ELSE CAST(0 AS NUMERIC) END) <> CAST(0
				AS NUMERIC) OR (CASE WHEN SUM(T2.Fld38462Balance_) IS NULL THEN CAST(0 AS
				NUMERIC) WHEN MAX(T11._Kind) = CAST(0 AS NUMERIC) OR MAX(T11._Kind) = CAST(2 AS
				NUMERIC) AND SUM(T2.Fld38462Balance_) > CAST(0 AS NUMERIC) THEN
				SUM(T2.Fld38462Balance_) ELSE CAST(0 AS NUMERIC) END) <> CAST(0 AS NUMERIC) OR
				(CASE WHEN SUM(T2.Fld38463Balance_) IS NULL THEN CAST(0 AS NUMERIC) WHEN
				MAX(T11._Kind) = CAST(0 AS NUMERIC) OR MAX(T11._Kind) = CAST(2 AS NUMERIC) AND
				SUM(T2.Fld38463Balance_) > CAST(0 AS NUMERIC) THEN SUM(T2.Fld38463Balance_)
				ELSE CAST(0 AS NUMERIC) END) <> CAST(0 AS NUMERIC) OR (CASE WHEN
				SUM(T2.Fld38465Balance_) IS NULL THEN CAST(0 AS NUMERIC) WHEN MAX(T11._Kind) =
				CAST(0 AS NUMERIC) OR MAX(T11._Kind) = CAST(2 AS NUMERIC) AND
				SUM(T2.Fld38465Balance_) > CAST(0 AS NUMERIC) THEN SUM(T2.Fld38465Balance_)
				ELSE CAST(0 AS NUMERIC) END) <> CAST(0 AS NUMERIC) OR (CASE WHEN
				SUM(T2.Fld38464Balance_) IS NULL THEN CAST(0 AS NUMERIC) WHEN MAX(T11._Kind) =
				CAST(0 AS NUMERIC) OR MAX(T11._Kind) = CAST(2 AS NUMERIC) AND
				SUM(T2.Fld38464Balance_) > CAST(0 AS NUMERIC) THEN SUM(T2.Fld38464Balance_)
				ELSE CAST(0 AS NUMERIC) END) <> CAST(0 AS NUMERIC)) T1;
				`,
		},
		{
			query: `(SELECT CAST('НДСЗаписиКнигиПродаж'::mvarchar AS MVARCHAR(27)) FROM _AccumRg55125 T1 WHERE ((T1._Fld2331 = CAST(0 AS NUMERIC))) AND ((T1._RecorderTRef = '\\000\\000\\004'''::bytea AND T1._RecorderRRef = '\\243\\035\\024\\332\\351\\261\\232H\\021\\346\\036\\227,\\307\\257\\322'::bytea)) LIMIT 1) UNION ALL (SELECT CAST('НДСсАвансов'::mvarchar AS MVARCHAR(27)) FROM _AccumRg55325 T2 WHERE ((T2._Fld2331 = CAST(0 AS NUMERIC))) AND ((T2._RecorderTRef = '\\000\\000\\004'''::bytea AND T2._RecorderRRef = '\\243\\035\\024\\332\\351\\261\\232H\\021\\346\\036\\227,\\307\\257\\322'::bytea)) LIMIT 1) UNION ALL (SELECT CAST('НДСНачисленный'::mvarchar AS MVARCHAR(27)) FROM _AccumRg55208 T3 WHERE ((T3._Fld2331 = CAST(0 AS NUMERIC))) AND ((T3._RecorderTRef = '\\000\\000\\004'''::bytea AND T3._RecorderRRef = '\\243\\035\\024\\332\\351\\261\\232H\\021\\346\\036\\227,\\307\\257\\322'::bytea)) LIMIT 1) UNION ALL (SELECT CAST('НДСПредъявленный'::mvarchar AS MVARCHAR(27)) FROM _AccumRg55258 T4 WHERE ((T4._Fld2331 = CAST(0 AS NUMERIC))) AND ((T4._RecorderTRef = '\\000\\000\\004'''::bytea AND T4._RecorderRRef = '\\243\\035\\024\\332\\351\\261\\232H\\021\\346\\036\\227,\\307\\257\\322'::bytea)) LIMIT 1) UNION ALL (SELECT CAST('Хозрасчетный'::mvarchar AS MVARCHAR(27)) FROM _AccRg38456 T5 WHERE ((T5._Fld2331 = CAST(0 AS NUMERIC))) AND ((T5._RecorderTRef = '\\000\\000\\004'''::bytea AND T5._RecorderRRef = '\\243\\035\\024\\332\\351\\261\\232H\\021\\346\\036\\227,\\307\\257\\322'::bytea)) LIMIT 1) UNION ALL (SELECT 'ЗакупленныеТоварыКомитентов'::mvarchar FROM _AccumRg54444 T6 WHERE ((T6._Fld2331 = CAST(0 AS NUMERIC))) AND ((T6._RecorderTRef = '\\000\\000\\004'''::bytea AND T6._RecorderRRef = '\\243\\035\\024\\332\\351\\261\\232H\\021\\346\\036\\227,\\307\\257\\322'::bytea)) LIMIT 1)`,
			err:   nil,
		},
		{
			query: `INSERT INTO pg_temp.tt20 (_Q_000_F_000RRef, _Q_000_F_001RRef, _Q_000_F_002_TYPE, _Q_000_F_002_RTRef, _Q_000_F_002_RRRef, _Q_000_F_003_TYPE, _Q_000_F_003_RTRef, _Q_000_F_003_RRRef, _Q_000_F_004_TYPE, _Q_000_F_004_RTRef, _Q_000_F_004_RRRef, _Q_000_F_005RRef, _Q_000_F_006RRef, _Q_000_F_007, _Q_000_F_008, _Q_000_F_009) SELECT T1.AccountRRef, T1.Fld38458RRef, T1.Value1_TYPE, T1.Value1_RTRef, T1.Value1_RRRef, T1.Value2_TYPE, T1.Value2_RTRef, T1.Value2_RRRef, T1.Value3_TYPE, T1.Value3_RTRef, T1.Value3_RRRef, T1.Fld38457RRef, T1.Fld38459RRef, T1.Fld38460Balance_, T1.Fld38461Balance_, T1.Fld38463Balance_ FROM (SELECT T2.AccountRRef AS AccountRRef, T2.Fld38458RRef AS Fld38458RRef, T2.Value1_TYPE AS Value1_TYPE, T2.Value1_RTRef AS Value1_RTRef, T2.Value1_RRRef AS Value1_RRRef, T2.Value2_TYPE AS Value2_TYPE, T2.Value2_RTRef AS Value2_RTRef, T2.Value2_RRRef AS Value2_RRRef, T2.Value3_TYPE AS Value3_TYPE, T2.Value3_RTRef AS Value3_RTRef, T2.Value3_RRRef AS Value3_RRRef, T2.Fld38457RRef AS Fld38457RRef, T2.Fld38459RRef AS Fld38459RRef, CASE WHEN SUM(T2.Fld38461Balance_) IS NULL THEN CAST(0 AS NUMERIC) ELSE SUM(T2.Fld38461Balance_) END AS Fld38461Balance_, 
			CASE WHEN SUM(T2.Fld38460Balance_) IS NULL THEN CAST(0 AS NUMERIC) ELSE SUM(T2.Fld38460Balance_) END AS Fld38460Balance_, CASE WHEN SUM(T2.Fld38463Balance_) IS NULL THEN CAST(0 AS NUMERIC) ELSE SUM(T2.Fld38463Balance_) END AS Fld38463Balance_ FROM (SELECT T3._AccountRRef AS AccountRRef, T3._Fld38458RRef AS Fld38458RRef, T3._Value1_TYPE AS Value1_TYPE, T3._Value1_RTRef AS Value1_RTRef, T3._Value1_RRRef AS Value1_RRRef, T3._Value2_TYPE AS Value2_TYPE, T3._Value2_RTRef AS Value2_RTRef, T3._Value2_RRRef AS Value2_RRRef, T3._Value3_TYPE AS Value3_TYPE, T3._Value3_RTRef AS Value3_RTRef, T3._Value3_RRRef AS Value3_RRRef, T3._Fld38457RRef AS Fld38457RRef, T3._Fld38459RRef AS Fld38459RRef, T3._Fld38461 AS Fld38461Balance_, T3._Fld38460 AS Fld38460Balance_, T3._Fld38463 AS Fld38463Balance_ FROM _AccRgAT338491 T3 INNER JOIN pg_temp.tt17 T4 ON T4._IDRRef = T3._AccountRRef AND T4._LineNo1 = CAST(1 AS NUMERIC) AND T4._LineNo2 = CAST(2 AS NUMERIC) AND T4._LineNo3 = CAST(3 AS NUMERIC) AND T4._Cnt = CAST(3 AS NUMERIC) WHERE ((T3._Fld2331 = CAST(0 AS NUMERIC))) AND (((T3._Fld38457RRef = '\\\\243\\\\035\\\\024\\\\332\\\\351\\\\261\\\\232H\\\\021\\\\346\\\\034\\\\332\\\\251\\\\350\\\\264\\\\011'::bytea) AND (T3._Value1_TYPE = '\\\\010'::bytea AND T3._Value1_RTRef = '\\\\000\\\\000\\\\001\\\\037'::bytea AND T3._Value1_RRRef IN ('\\\\243\\\\035\\\\024\\\\332\\\\351\\\\261\\\\232H\\\\021\\\\346\\\\035\\\\305\\\\236\\\\035\\\\211Z'::bytea)) AND (T3._Value2_TYPE = '\\\\010'::bytea AND T3._Value2_RTRef = '\\\\000\\\\000\\\\000\\\\237'::bytea AND T3._Value2_RRRef IN ('\\\\243\\\\035\\\\024\\\\332\\\\351\\\\261\\\\232H\\\\021\\\\346\\\\036g\\\\314M\\\\226a'::bytea))) AND T3._Period = '2025-02-01 00:00:00'::timestamp 
			AND (T3._Fld38461 <> CAST(0 AS NUMERIC) OR T3._Fld38460 <> CAST(0 AS NUMERIC) OR T3._Fld38463 <> CAST(0 AS NUMERIC))) UNION ALL SELECT T5._AccountDtRRef AS AccountRRef, T5._Fld38458DtRRef AS Fld38458RRef, T6._Value_TYPE AS Value1_TYPE, T6._Value_RTRef AS Value1_RTRef, T6._Value_RRRef AS Value1_RRRef, T7._Value_TYPE AS Value2_TYPE, T7._Value_RTRef AS Value2_RTRef, T7._Value_RRRef AS Value2_RRRef, CASE WHEN T5._KindDt1RRef = '\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\373(\\\\210'::bytea THEN T5._ValueDt1_TYPE WHEN T5._KindDt2RRef = '\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\373(\\\\210'::bytea THEN T5._ValueDt2_TYPE WHEN T5._KindDt3RRef = '\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\373(\\\\210'::bytea THEN T5._ValueDt3_TYPE ELSE CAST(NULL AS BYTEA) END AS Value3_TYPE, CASE WHEN T5._KindDt1RRef = '\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\373(\\\\210'::bytea THEN T5._ValueDt1_RTRef WHEN T5._KindDt2RRef = '\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\373(\\\\210'::bytea THEN T5._ValueDt2_RTRef WHEN T5._KindDt3RRef = '\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\373(\\\\210'::bytea THEN T5._ValueDt3_RTRef ELSE CASE WHEN CAST(NULL AS BYTEA) IS NOT NULL THEN '\\\\000\\\\000\\\\000\\\\000'::bytea END END AS Value3_RTRef, CASE WHEN T5._KindDt1RRef = '\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\373(\\\\210'::bytea THEN T5._ValueDt1_RRRef WHEN T5._KindDt2RRef = '\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\373(\\\\210'::bytea THEN T5._ValueDt2_RRRef WHEN T5._KindDt3RRef = '\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\373(\\\\210'::bytea THEN T5._ValueDt3_RRRef ELSE CASE WHEN CAST(NULL AS BYTEA) IS NOT NULL THEN '\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000'::bytea END END AS Value3_RRRef, T5._Fld38457RRef AS Fld38457RRef, T5._Fld38459DtRRef AS Fld38459RRef, CAST(-T5._Fld38461Dt AS NUMERIC(21, 2)) AS Fld38461Balance_, CAST(-T5._Fld38460 AS NUMERIC(21, 2)) AS Fld38460Balance_, CAST(-T5._Fld38463Dt AS NUMERIC(21, 2)) AS Fld38463Balance_ FROM _AccRg38456 T5 INNER JOIN _AccRgED38493 T6 ON T6._RecorderTRef = T5._RecorderTRef AND T6._RecorderRRef = T5._RecorderRRef AND T6._LineNo = T5._LineNo AND T6._Period = T5._Period AND T6._PeriodAdjustment = T5._PeriodAdjustment AND T6._Correspond = CAST(0 AS NUMERIC) 
			AND T6._KindRRef = '\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\373(\\\\214'::bytea AND (T6._Period >= '2025-01-30 12:00:00'::timestamp AND NOT ((T6._Period = '2025-01-30 12:00:00'::timestamp AND T6._PeriodAdjustment < CAST(0 AS NUMERIC))) AND NOT ((T6._Period = '2025-01-30 12:00:00'::timestamp AND T6._PeriodAdjustment = CAST(0 AS NUMERIC) AND (T6._RecorderTRef < '\\\\000\\\\000\\\\003\\\\361'::bytea OR T6._RecorderTRef = '\\\\000\\\\000\\\\003\\\\361'::bytea AND T6._RecorderRRef < '\\\\243\\\\035\\\\024\\\\332\\\\351\\\\261\\\\232H\\\\021\\\\346\\\\036\\\\227?\\\\377\\\\273>'::bytea)))) AND (T6._Period <= '2025-02-01 00:00:00'::timestamp AND NOT ((T6._Period = '2025-02-01 00:00:00'::timestamp AND T6._PeriodAdjustment >= CAST(0 AS NUMERIC)))) INNER JOIN _AccRgED38493 T7 ON T7._RecorderTRef = T5._RecorderTRef AND T7._RecorderRRef = T5._RecorderRRef AND T7._LineNo = T5._LineNo AND T7._Period = T5._Period AND T7._PeriodAdjustment = T5._PeriodAdjustment AND T7._Correspond = CAST(0 AS NUMERIC) AND T7._KindRRef = '\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\373(\\\\206'::bytea AND (T7._Period >= '2025-01-30 12:00:00'::timestamp AND NOT ((T7._Period = '2025-01-30 12:00:00'::timestamp AND T7._PeriodAdjustment < CAST(0 AS NUMERIC))) AND NOT ((T7._Period = '2025-01-30 12:00:00'::timestamp AND T7._PeriodAdjustment = CAST(0 AS NUMERIC) AND (T7._RecorderTRef < '\\\\000\\\\000\\\\003\\\\361'::bytea OR T7._RecorderTRef = '\\\\000\\\\000\\\\003\\\\361'::bytea AND T7._RecorderRRef < '\\\\243\\\\035\\\\024\\\\332\\\\351\\\\261\\\\232H\\\\021\\\\346\\\\036\\\\227?\\\\377\\\\273>'::bytea)))) AND (T7._Period <= '2025-02-01 00:00:00'::timestamp AND NOT ((T7._Period = '2025-02-01 00:00:00'::timestamp AND T7._PeriodAdjustment >= CAST(0 AS NUMERIC)))) WHERE ((((T5._Fld2331 = CAST(0 AS NUMERIC))) AND (T6._Fld2331 = CAST(0 AS NUMERIC))) AND (T7._Fld2331 = CAST(0 AS NUMERIC))) AND (T5._Active = TRUE AND T5._AccountDtRRef <> '\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000'::bytea AND ((T5._AccountDtRRef IN ('\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\227\\\\201\\\\263\\\\376'::bytea))) AND ((T5._Fld38457RRef = '\\\\243\\\\035\\\\024\\\\332\\\\351\\\\261\\\\232H\\\\021\\\\346\\\\034\\\\332\\\\251\\\\350\\\\264\\\\011'::bytea) AND (T6._Value_TYPE = '\\\\010'::bytea AND T6._Value_RTRef = '\\\\000\\\\000\\\\001\\\\037'::bytea AND T6._Value_RRRef IN ('\\\\243\\\\035\\\\024\\\\332\\\\351\\\\261\\\\232H\\\\021\\\\346\\\\035\\\\305\\\\236\\\\035\\\\211Z'::bytea)) AND (T7._Value_TYPE = '\\\\010'::bytea AND T7._Value_RTRef = '\\\\000\\\\000\\\\000\\\\237'::bytea AND T7._Value_RRRef IN ('\\\\243\\\\035\\\\024\\\\332\\\\351\\\\261\\\\232H\\\\021\\\\346\\\\036g\\\\314M\\\\226a'::bytea))) AND (T5._Period >= '2025-01-30 12:00:00'::timestamp AND NOT ((T5._Period = '2025-01-30 12:00:00'::timestamp AND T5._PeriodAdjustment < CAST(0 AS NUMERIC))) AND NOT ((T5._Period = '2025-01-30 12:00:00'::timestamp AND T5._PeriodAdjustment = CAST(0 AS NUMERIC) AND (T5._RecorderTRef < '\\\\000\\\\000\\\\003\\\\361'::bytea OR T5._RecorderTRef = '\\\\000\\\\000\\\\003\\\\361'::bytea AND T5._RecorderRRef < '\\\\243\\\\035\\\\024\\\\332\\\\351\\\\261\\\\232H\\\\021\\\\346\\\\036\\\\227?\\\\377\\\\273>'::bytea)))) AND (T5._Period <= '2025-02-01 00:00:00'::timestamp AND NOT ((T5._Period = '2025-02-01 00:00:00'::timestamp AND T5._PeriodAdjustment >= CAST(0 AS NUMERIC)))) AND CASE WHEN T5._KindDt1RRef = '\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\373(\\\\210'::bytea THEN T5._ValueDt1_TYPE WHEN T5._KindDt2RRef = '\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\373(\\\\210'::bytea THEN T5._ValueDt2_TYPE WHEN T5._KindDt3RRef = '\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\373(\\\\210'::bytea THEN T5._ValueDt3_TYPE ELSE CAST(NULL AS BYTEA) END IS NOT NULL AND CASE WHEN T5._KindDt1RRef = '\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\373(\\\\210'::bytea THEN T5._ValueDt1_RTRef WHEN T5._KindDt2RRef = '\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\373(\\\\210'::bytea THEN T5._ValueDt2_RTRef WHEN T5._KindDt3RRef = '\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\373(\\\\210'::bytea THEN T5._ValueDt3_RTRef ELSE CAST(NULL AS BYTEA) END IS NOT NULL AND CASE WHEN T5._KindDt1RRef = '\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\373(\\\\210'::bytea THEN T5._ValueDt1_RRRef WHEN T5._KindDt2RRef = '\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\373(\\\\210'::bytea THEN T5._ValueDt2_RRRef WHEN T5._KindDt3RRef = '\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\373(\\\\210'::bytea THEN T5._ValueDt3_RRRef ELSE CAST(NULL AS BYTEA) END IS NOT NULL) UNION ALL SELECT T8._AccountCtRRef AS AccountRRef, T8._Fld38458CtRRef AS Fld38458RRef, T9._Value_TYPE AS Value1_TYPE, T9._Value_RTRef AS Value1_RTRef, T9._Value_RRRef AS Value1_RRRef, T10._Value_TYPE AS Value2_TYPE, T10._Value_RTRef AS Value2_RTRef, T10._Value_RRRef AS Value2_RRRef, CASE WHEN T8._KindCt1RRef = '\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\373(\\\\210'::bytea THEN T8._ValueCt1_TYPE WHEN T8._KindCt2RRef = '\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\373(\\\\210'::bytea THEN T8._ValueCt2_TYPE WHEN T8._KindCt3RRef = '\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\373(\\\\210'::bytea THEN T8._ValueCt3_TYPE ELSE CAST(NULL AS BYTEA) END AS Value3_TYPE, CASE WHEN T8._KindCt1RRef = '\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\373(\\\\210'::bytea THEN T8._ValueCt1_RTRef WHEN T8._KindCt2RRef = '\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\373(\\\\210'::bytea THEN T8._ValueCt2_RTRef WHEN T8._KindCt3RRef = '\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\373(\\\\210'::bytea THEN T8._ValueCt3_RTRef ELSE CASE WHEN CAST(NULL AS BYTEA) IS NOT NULL THEN '\\\\000\\\\000\\\\000\\\\000'::bytea END END AS Value3_RTRef, CASE WHEN T8._KindCt1RRef = '\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\373(\\\\210'::bytea THEN T8._ValueCt1_RRRef WHEN T8._KindCt2RRef = '\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\373(\\\\210'::bytea THEN T8._ValueCt2_RRRef WHEN T8._KindCt3RRef = '\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\373(\\\\210'::bytea THEN T8._ValueCt3_RRRef ELSE CASE WHEN CAST(NULL AS BYTEA) IS NOT NULL THEN '\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000'::bytea END END AS Value3_RRRef, T8._Fld38457RRef AS Fld38457RRef, T8._Fld38459CtRRef AS Fld38459RRef, CAST(T8._Fld38461Ct AS NUMERIC(21, 2)) AS Fld38461Balance_, CAST(T8._Fld38460 AS NUMERIC(21, 2)) AS Fld38460Balance_, CAST(T8._Fld38463Ct AS NUMERIC(21, 2)) AS Fld38463Balance_ FROM _AccRg38456 T8 INNER JOIN _AccRgED38493 T9 ON T9._RecorderTRef = T8._RecorderTRef AND T9._RecorderRRef = T8._RecorderRRef AND T9._LineNo = T8._LineNo AND T9._Period = T8._Period AND T9._PeriodAdjustment = T8._PeriodAdjustment AND T9._Correspond = CAST(1 AS NUMERIC) AND T9._KindRRef = '\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\373(\\\\214'::bytea AND (T9._Period >= '2025-01-30 12:00:00'::timestamp AND NOT ((T9._Period = '2025-01-30 12:00:00'::timestamp AND T9._PeriodAdjustment < CAST(0 AS NUMERIC))) AND NOT ((T9._Period = '2025-01-30 12:00:00'::timestamp AND T9._PeriodAdjustment = CAST(0 AS NUMERIC) AND (T9._RecorderTRef < '\\\\000\\\\000\\\\003\\\\361'::bytea OR T9._RecorderTRef = '\\\\000\\\\000\\\\003\\\\361'::bytea AND T9._RecorderRRef < '\\\\243\\\\035\\\\024\\\\332\\\\351\\\\261\\\\232H\\\\021\\\\346\\\\036\\\\227?\\\\377\\\\273>'::bytea)))) AND (T9._Period <= '2025-02-01 00:00:00'::timestamp AND NOT ((T9._Period = '2025-02-01 00:00:00'::timestamp AND T9._PeriodAdjustment >= CAST(0 AS NUMERIC)))) INNER JOIN _AccRgED38493 T10 ON T10._RecorderTRef = T8._RecorderTRef AND T10._RecorderRRef = T8._RecorderRRef AND T10._LineNo = T8._LineNo AND T10._Period = T8._Period AND T10._PeriodAdjustment = T8._PeriodAdjustment AND T10._Correspond = CAST(1 AS NUMERIC) AND T10._KindRRef = '\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\373(\\\\206'::bytea AND (T10._Period >= '2025-01-30 12:00:00'::timestamp AND NOT ((T10._Period = '2025-01-30 12:00:00'::timestamp AND T10._PeriodAdjustment < CAST(0 AS NUMERIC))) AND NOT ((T10._Period = '2025-01-30 12:00:00'::timestamp AND T10._PeriodAdjustment = CAST(0 AS NUMERIC) AND (T10._RecorderTRef < '\\\\000\\\\000\\\\003\\\\361'::bytea OR T10._RecorderTRef = '\\\\000\\\\000\\\\003\\\\361'::bytea AND T10._RecorderRRef < '\\\\243\\\\035\\\\024\\\\332\\\\351\\\\261\\\\232H\\\\021\\\\346\\\\036\\\\227?\\\\377\\\\273>'::bytea)))) AND (T10._Period <= '2025-02-01 00:00:00'::timestamp AND NOT ((T10._Period = '2025-02-01 00:00:00'::timestamp AND T10._PeriodAdjustment >= CAST(0 AS NUMERIC)))) WHERE ((((T8._Fld2331 = CAST(0 AS NUMERIC))) AND (T9._Fld2331 = CAST(0 AS NUMERIC))) AND (T10._Fld2331 = CAST(0 AS NUMERIC))) AND (T8._Active = TRUE AND T8._AccountCtRRef <> '\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000\\\\000'::bytea AND ((T8._AccountCtRRef IN ('\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\227\\\\201\\\\263\\\\376'::bytea))) AND ((T8._Fld38457RRef = '\\\\243\\\\035\\\\024\\\\332\\\\351\\\\261\\\\232H\\\\021\\\\346\\\\034\\\\332\\\\251\\\\350\\\\264\\\\011'::bytea) AND (T9._Value_TYPE = '\\\\010'::bytea 
			AND T9._Value_RTRef = '\\\\000\\\\000\\\\001\\\\037'::bytea AND T9._Value_RRRef IN ('\\\\243\\\\035\\\\024\\\\332\\\\351\\\\261\\\\232H\\\\021\\\\346\\\\035\\\\305\\\\236\\\\035\\\\211Z'::bytea)) AND (T10._Value_TYPE = '\\\\010'::bytea AND T10._Value_RTRef = '\\\\000\\\\000\\\\000\\\\237'::bytea AND T10._Value_RRRef IN ('\\\\243\\\\035\\\\024\\\\332\\\\351\\\\261\\\\232H\\\\021\\\\346\\\\036g\\\\314M\\\\226a'::bytea))) AND (T8._Period >= '2025-01-30 12:00:00'::timestamp AND NOT ((T8._Period = '2025-01-30 12:00:00'::timestamp AND T8._PeriodAdjustment < CAST(0 AS NUMERIC))) AND NOT ((T8._Period = '2025-01-30 12:00:00'::timestamp AND T8._PeriodAdjustment = CAST(0 AS NUMERIC) AND (T8._RecorderTRef < '\\\\000\\\\000\\\\003\\\\361'::bytea OR T8._RecorderTRef = '\\\\000\\\\000\\\\003\\\\361'::bytea AND T8._RecorderRRef < '\\\\243\\\\035\\\\024\\\\332\\\\351\\\\261\\\\232H\\\\021\\\\346\\\\036\\\\227?\\\\377\\\\273>'::bytea)))) AND (T8._Period <= '2025-02-01 00:00:00'::timestamp AND NOT ((T8._Period = '2025-02-01 00:00:00'::timestamp AND T8._PeriodAdjustment >= CAST(0 AS NUMERIC)))) AND CASE WHEN T8._KindCt1RRef = '\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\373(\\\\210'::bytea THEN T8._ValueCt1_TYPE WHEN T8._KindCt2RRef = '\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\373(\\\\210'::bytea THEN T8._ValueCt2_TYPE WHEN T8._KindCt3RRef = '\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\373(\\\\210'::bytea THEN T8._ValueCt3_TYPE ELSE CAST(NULL AS BYTEA) END IS NOT NULL AND CASE WHEN T8._KindCt1RRef = '\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\373(\\\\210'::bytea THEN T8._ValueCt1_RTRef WHEN T8._KindCt2RRef = '\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\373(\\\\210'::bytea THEN T8._ValueCt2_RTRef WHEN T8._KindCt3RRef = '\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\373(\\\\210'::bytea THEN T8._ValueCt3_RTRef ELSE CAST(NULL AS BYTEA) END IS NOT NULL AND CASE WHEN T8._KindCt1RRef = '\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\373(\\\\210'::bytea THEN T8._ValueCt1_RRRef WHEN T8._KindCt2RRef = '\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\373(\\\\210'::bytea THEN T8._ValueCt2_RRRef WHEN T8._KindCt3RRef = '\\\\226S0\\\\205\\\\251=\\\\334\\\\242\\\\021\\\\345\\\\314\\\\015\\\\214\\\\373(\\\\210'::bytea THEN T8._ValueCt3_RRRef ELSE CAST(NULL AS BYTEA) END IS NOT NULL)) T2 GROUP BY T2.AccountRRef, T2.Fld38458RRef, T2.Value1_TYPE, T2.Value1_RTRef, T2.Value1_RRRef, T2.Value2_TYPE, T2.Value2_RTRef, T2.Value2_RRRef, T2.Value3_TYPE, T2.Value3_RTRef, T2.Value3_RRRef, T2.Fld38457RRef, T2.Fld38459RRef HAVING (CASE WHEN SUM(T2.Fld38461Balance_) IS NULL THEN CAST(0 AS NUMERIC) ELSE SUM(T2.Fld38461Balance_) END) <> CAST(0 AS NUMERIC) OR (CASE WHEN SUM(T2.Fld38460Balance_) IS NULL THEN CAST(0 AS NUMERIC) ELSE SUM(T2.Fld38460Balance_) END) <> CAST(0 AS NUMERIC) OR (CASE WHEN SUM(T2.Fld38463Balance_) IS NULL THEN CAST(0 AS NUMERIC) ELSE SUM(T2.Fld38463Balance_) END) <> CAST(0 AS NUMERIC)) T1",`,
		},

		{
			query: ` INSERT INTO pg_temp.tt3 (_Fld195RRef) SELECT T1._Fld195RRef FROM _Seq194 T1 WHERE T1._RecorderRRef = '\\262\\372\\373b\\253\\345-\\026\\021\\361z\\305_\\0236\\375'::bytea`,
			err:   nil,
		},

		{
			query: `SELECT T1._Period, T1._RecorderRRef, T1._LineNo, T1._Active, T1._RecordKind, T1._Fld184RRef, T1._Fld185RRef, T1._Fld186RRef, T1._Fld187RRef, T1._Fld188, T1._Fld189 FROM _AccumRg183 T1 WHERE T1._RecorderRRef = '\\262\\372\\373b\\253\\345-\\026\\021\\361z\\305_\\0236\\375'::bytea ORDER BY T1._LineNo`,
			err:   nil,
		},

		{
			query: `SET STATEMENT_TIMEOUT TO 20000; SELECT pg_advisory_xact_lock((SELECT oid::bigint FROM pg_class WHERE relname = '_accrg45')); SET STATEMENT_TIMEOUT TO DEFAULT;`,
		},

		{
			query: `SELECT T3._C_1RRef AS IDRRef, T3._C_2 AS OffBalance_, T3._C_3 AS Fld36_, T3._C_4 AS Fld37_, T3.SDBL_IDENTITY AS SDBL_IDENTITY FROM pg_temp.tt8 T3`,
		},

		{
			query: `SELECT T1._IDRRef FROM _Node10 T1 WHERE NOT ((T1._IDRRef IN ('\\256\\322\\014$\\230\\031e\\365M\\361B(\\356\\026q\\340'::bytea)))`,
		},

		{
			query: `UPDATE _AccRgOpt79 SET _MinPeriod = '2026-07-01 00:00:00'::timestamp WHERE _AccRgOpt79._RegID = '\\001Vax\\326\\3324I\\265k\\235S:\\344\\211\\007'::bytea AND _AccRgOpt79._MinPeriod > '2026-07-01 00:00:00'::timestamp`,
		},

		{
			query: `SELECT T4._LineNo, T4._DimKindRRef, T5._Type, T6.SDBL_IDENTITY AS SDBL_IDENTITY FROM _Acc11_ExtDim38 T4 INNER JOIN pg_temp.tt8 T6 ON T6._TTC_1 = T4._Acc11_IDRRef LEFT OUTER JOIN _Chrc34 T5 ON T4._DimKindRRef = T5._IDRRef ORDER BY 4 ASC`,
		},
	} {
		tmp, _, err := lyx.Parse(tt.query)

		assert.NoError(err, tt.query)
		assert.NotNil(tmp, tt.query)
	}

}

func TestWindowSpecifications(t *testing.T) {
	assert := assert.New(t)

	type tcase struct {
		query string
		exp   lyx.Node
		err   error
	}

	for _, tt := range []tcase{
		{
			query: `select bool_and(l.id is not null) over (rows unbounded preceding) as contiguous
                        from candidates`,
			exp: &lyx.Select{
				FromClause: []lyx.FromClauseNode{
					&lyx.RangeVar{RelationName: "candidates"},
				},
				Where: &lyx.AExprEmpty{},
				TargetList: []lyx.Node{
					&lyx.ResTarget{
						Name: "contiguous",
						Value: &lyx.FuncApplication{
							Name: "bool_and",
							Args: []lyx.Node{
								&lyx.ColumnRef{
									TableAlias: "l",
									ColName:    "id",
								},
							},
							Over: &lyx.WindowDef{},
						},
					},
				},
			},
		},
		{
			query: `select bool_and(l.id is not null) over (rows unbounded following) as contiguous
                        from candidates`,
			exp: &lyx.Select{
				FromClause: []lyx.FromClauseNode{
					&lyx.RangeVar{RelationName: "candidates"},
				},
				Where: &lyx.AExprEmpty{},
				TargetList: []lyx.Node{
					&lyx.ResTarget{
						Name: "contiguous",
						Value: &lyx.FuncApplication{
							Name: "bool_and",
							Args: []lyx.Node{
								&lyx.ColumnRef{
									TableAlias: "l",
									ColName:    "id",
								},
							},
							Over: &lyx.WindowDef{},
						},
					},
				},
			},
		},
		{
			query: `SELECT id
                    FROM queue_rows
                    WINDOW queue_scope AS (PARTITION BY internal_partition, queue_key)`,
			exp: &lyx.Select{
				FromClause: []lyx.FromClauseNode{
					&lyx.RangeVar{RelationName: "queue_rows"},
				},
				Where: &lyx.AExprEmpty{},
				TargetList: []lyx.Node{
					&lyx.ColumnRef{
						ColName: "id",
					},
				},
			},
		},
		{
			query: `WITH checked_rows AS MATERIALIZED (
				SELECT id
				FROM queue_rows
				WINDOW a AS (PARTITION BY internal_partition)
			)
			SELECT 1;`,
			exp: &lyx.Select{
				WithClause: []*lyx.CommonTableExpr{
					{
						Name: "checked_rows",
						SubQuery: &lyx.Select{
							FromClause: []lyx.FromClauseNode{
								&lyx.RangeVar{
									RelationName: "queue_rows",
								},
							},
							TargetList: []lyx.Node{
								&lyx.ColumnRef{
									ColName: "id",
								},
							},
							Where: &lyx.AExprEmpty{},
						},
					},
				},
				TargetList: []lyx.Node{
					&lyx.AExprIConst{Value: 1},
				},
				Where: &lyx.AExprEmpty{},
			},
		},
		{
			query: `SELECT sum(v) OVER w 
					FROM t 
					WINDOW w AS (
						ORDER BY x RANGE 
						BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW
					)`,
			exp: &lyx.Select{
				FromClause: []lyx.FromClauseNode{
					&lyx.RangeVar{
						RelationName: "t",
					},
				},
				Where: &lyx.AExprEmpty{},
				TargetList: []lyx.Node{
					&lyx.FuncApplication{
						Name: "sum",
						Args: []lyx.Node{
							&lyx.ColumnRef{
								ColName: "v",
							},
						},
						Over: &lyx.WindowDef{
							Name: "w",
						},
					},
				},
			},
		},
		{
			query: `SELECT sum(v) OVER w FROM t WINDOW w AS (ORDER BY x GROUPS CURRENT ROW);`,
			exp: &lyx.Select{
				FromClause: []lyx.FromClauseNode{
					&lyx.RangeVar{
						RelationName: "t",
					},
				},
				Where: &lyx.AExprEmpty{},
				TargetList: []lyx.Node{
					&lyx.FuncApplication{
						Name: "sum",
						Args: []lyx.Node{
							&lyx.ColumnRef{
								ColName: "v",
							},
						},
						Over: &lyx.WindowDef{
							Name: "w",
						},
					},
				},
			},
		},
		{
			query: `SELECT sum(v) OVER w FROM t WINDOW w AS (ORDER BY x ROWS UNBOUNDED PRECEDING EXCLUDE CURRENT ROW);`,
			exp: &lyx.Select{
				FromClause: []lyx.FromClauseNode{
					&lyx.RangeVar{
						RelationName: "t",
					},
				},
				Where: &lyx.AExprEmpty{},
				TargetList: []lyx.Node{
					&lyx.FuncApplication{
						Name: "sum",
						Args: []lyx.Node{
							&lyx.ColumnRef{
								ColName: "v",
							},
						},
						Over: &lyx.WindowDef{
							Name: "w",
						},
					},
				},
			},
		},
		{
			query: `SELECT 1 WINDOW groups AS ();`,
			exp: &lyx.Select{
				TargetList: []lyx.Node{
					&lyx.AExprIConst{Value: 1},
				},
				Where: &lyx.AExprEmpty{},
			},
		},
	} {
		tmp, _, err := lyx.Parse(tt.query)

		if !assert.NoError(err, tt.query) {
			continue
		}

		assert.Equal(tt.exp, tmp[0], tt.query)
	}
}
