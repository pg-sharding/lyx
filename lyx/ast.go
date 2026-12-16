package lyx

// ParseLoc represents the location of a token within the original query
// text, measured as a byte offset from the start of the query, like the
// ParseLoc typedef in PostgreSQL. ParseLocUnknown means the location is
// unknown.
type ParseLoc = int

// ParseLocUnknown is used for unknown locations, as in PostgreSQL.
const ParseLocUnknown ParseLoc = -1

// Node represents any query.
type Node interface {
	iNode()
}

type ColumnRef struct {
	TableAlias string
	ColName    string
}

func (*ColumnRef) iNode() {}

// /*
//  * RangeVar - range variable, used in FROM clauses
//  *
//  * Also used to represent table names in utility statements; there, the alias
//  * field is not used, and inh tells whether to apply the operation
//  * recursively to child tables.  In some contexts it is also useful to carry
//  * a TEMP table indication here.
//  */
//  typedef struct RangeVar
//  {
// 	 NodeTag		type;
// 	 char	   *catalogname;	/* the catalog (database) name, or NULL */
// 	 char	   *schemaname;		/* the schema name, or NULL */
// 	 char	   *relname;		/* the relation/sequence name */
// 	 bool		inh;			/* expand rel by inheritance? recursively act
// 								  * on children? */
// 	 char		relpersistence; /* see RELPERSISTENCE_* in pg_class.h */
// 	 Alias	   *alias;			/* table alias & optional column aliases */
// 	 int			location;		/* token location, or -1 if unknown */
//  } RangeVar;

type FromClauseNode interface {
	SetAlias(string)
}

type RangeVar struct {
	SchemaName   string
	RelationName string
	Alias        string
	Only         bool
}

func (r *RangeVar) SetAlias(s string) {
	r.Alias = s
}

type SubLinkType string

const (
	ExistsSubLink = SubLinkType("EXISTS")
	ArraySubLink  = SubLinkType("ARRAY")
	ExprSubLink   = SubLinkType("EXPR")
)

type SubLink struct {
	Type      SubLinkType
	SubSelect Node
}

func (r *RangeVar) iNode() {}

// /*----------
//  * JoinExpr - for SQL JOIN expressions
//  *
//  * isNatural, usingClause, and quals are interdependent.  The user can write
//  * only one of NATURAL, USING(), or ON() (this is enforced by the grammar).
//  * If he writes NATURAL then parse analysis generates the equivalent USING()
//  * list, and from that fills in "quals" with the right equality comparisons.
//  * If he writes USING() then "quals" is filled with equality comparisons.
//  * If he writes ON() then only "quals" is set.  Note that NATURAL/USING
//  * are not equivalent to ON() since they also affect the output column list.
//  *
//  * alias is an Alias node representing the AS alias-clause attached to the
//  * join expression, or NULL if no clause.  NB: presence or absence of the
//  * alias has a critical impact on semantics, because a join with an alias
//  * restricts visibility of the tables/columns inside it.
//  *
//  * join_using_alias is an Alias node representing the join correlation
//  * name that SQL:2016 and later allow to be attached to JOIN/USING.
//  * Its column alias list includes only the common column names from USING,
//  * and it does not restrict visibility of the join's input tables.
//  *
//  * During parse analysis, an RTE is created for the Join, and its index
//  * is filled into rtindex.  This RTE is present mainly so that Vars can
//  * be created that refer to the outputs of the join.  The planner sometimes
//  * generates JoinExprs internally; these can have rtindex = 0 if there are
//  * no join alias variables referencing such joins.
//  *----------
//  */
//  typedef struct JoinExpr
//  {
// 	 NodeTag		type;
// 	 JoinType	jointype;		/* type of join */
// 	 bool		isNatural;		/* Natural join? Will need to shape table */
// 	 Node	   *larg;			/* left subtree */
// 	 Node	   *rarg;			/* right subtree */
// 	 List	   *usingClause;	/* USING clause, if any (list of String) */
// 	 Alias	   *join_using_alias;	/* alias attached to USING clause, if any */
// 	 Node	   *quals;			/* qualifiers on join, if any */
// 	 Alias	   *alias;			/* user-written alias clause, if any */
// 	 int			rtindex;		/* RT index assigned for join, or 0 */
//  } JoinExpr;

type JoinExpr struct {
	Larg     FromClauseNode
	Rarg     FromClauseNode
	JoinQual Node

	Alias string
}

type SubSelect struct {
	Arg   Node
	Alias string
}

type AExprEmpty struct {
}

func (*AExprEmpty) iNode() {
}

type AExprNot struct {
	Arg Node
}

func (*AExprNot) iNode() {
}

type AExprList struct {
	List []Node
}

func (*AExprList) iNode() {
}

type AExprSConst struct {
	Value string
}

type AExprIConst struct {
	Value int64
}

type AExprBConst struct {
	Value bool
}

// NULL
type AExprNConst struct {
	Value bool
}

func (*AExprIConst) iNode() {
}
func (*AExprSConst) iNode() {
}

func (*AExprBConst) iNode() {
}

func (*AExprNConst) iNode() {
}

type AExprOp struct {
	Left  Node
	Right Node

	Op string
}

type AExprIn struct {
	Expr    Node
	SubLink Node

	Op string
}

func (*AExprOp) iNode() {
}

func (r *JoinExpr) SetAlias(s string) {
	r.Alias = s
}

func (r *SubSelect) SetAlias(s string) {
	r.Alias = s
}

type CommonTableExpr struct {
	Name     string
	NameList []string
	SubQuery Node
}

type LimitOption int

const (
	LIMIT_OPTION_COUNT LimitOption = iota
	LIMIT_OPTION_WITH_TIES
)

/* Private struct for the result of opt_select_limit production */
type SelectLimit struct {
	LimitOffset Node
	LimitCount  Node
	// OffsetLoc is the location of the OFFSET token, if present,
	// or ParseLocUnknown, like the offsetLoc field of SelectLimit in
	// PostgreSQL.
	OffsetLoc ParseLoc
	// CountLoc is the location of the LIMIT/FETCH token, if present,
	// or ParseLocUnknown, like the countLoc field of SelectLimit in
	// PostgreSQL.
	CountLoc    ParseLoc
	LimitOption LimitOption
}

const (
	SORTBY_ASC = iota
	SORTBY_DESC
	SORTBY_DEFAULT
	SORTBY_USING
)

type SortBy struct {
	Node Node

	SortbyDir int64
}

const (
	LCS_FORKEYSHARE = iota + 1
	LCS_FORSHARE
	LCS_FORNOKEYUPDATE
	LCS_FORUPDATE
)

const (
	LockWaitBlock = iota
	LockWaitSkip
	LockWaitError
)

type LockingClause struct {
	LockedRels []FromClauseNode
	Strength   int64
	WaitPolicy int64
}

func (*LockingClause) iNode() {}

type Select struct {
	FromClause []FromClauseNode
	WithClause []*CommonTableExpr
	Where      Node
	GroupBy    Node
	TargetList []Node
	Distinct   bool

	SortClause []Node

	Limit         Node
	LockingClause []Node

	// Used in set operations
	Op   SetOperation
	LArg Node
	RArg Node
}

type Grant struct {
}

type ValueClause struct {
	Values [][]Node
	// ValuesLoc is the location of the VALUES token, or ParseLocUnknown.
	ValuesLoc ParseLoc
	// RowLocs contains [start, end) byte offsets for each VALUES row, including its parentheses.
	RowLocs [][2]ParseLoc
}

type Insert struct {
	TableRef FromClauseNode
	Columns  []string

	WithClause []*CommonTableExpr
	SubSelect  Node

	OnConflict Node

	Returning []Node
}

type Delete struct {
	TableRef FromClauseNode
	Where    Node

	WithClause []*CommonTableExpr

	Returning []Node
}

type Update struct {
	TableRef FromClauseNode
	Where    Node

	SetClause []Node

	WithClause []*CommonTableExpr

	Returning []Node
}

type TableElt struct {
	ColName string
	ColType string
}

type CreateTable struct {
	IfNotExists bool
	TableRv     FromClauseNode
	TableElts   []Node
	PartitionOf FromClauseNode
}

type CreateSchema struct {
}

type CreateSequence struct {
}

type CreateExtension struct {
	Extname string
}

type Alter struct {
}

type Cluster struct {
}

type VacuumStmt struct {
	IsVacuumcmd bool
}

type ExplainStmt struct {
	Query Node
}

type Truncate struct {
}

const (
	NoLock = iota
	AccessShareLock
	RowShareLock
	RowExclusiveLock
	ShareUpdateExclusiveLock
	ShareLock
	ShareRowExclusiveLock
	ExclusiveLock
	AccessExclusiveLock
)

type LockStmt struct {
	Relations []FromClauseNode
	Mode      int
	Nowait    bool
}

type Drop struct {
	RemoveType string
	MissingOk  bool
	Objects    []string
}

type DropTable struct {
	TableRv   []FromClauseNode
	MissingOk bool
}

type CreateIndex struct {
}

type DefineStmt struct {
}

type CreateFunctionStmt struct {
}

type CreateType struct {
}

type CreateRole struct {
}

type CreateDatabase struct {
}

type VarValue struct {
	Value string
}

type DiscardStmt struct {
	Kind string
}

type VarType string

const (
	VarTypeSet      = VarType("SET")
	VarTypeReset    = VarType("RESET")
	VarTypeResetAll = VarType("RESET ALL")
)

type VariableSetStmt struct {
	Kind    VarType
	Session bool
	IsLocal bool
	Default bool
	TxMode  []TransactionModeItem
	Name    string
	Value   []string
}

type VariableShowStmt struct {
	Name string
}

type SetOperation string

type ResTarget struct {
	Name  string
	Value Node
}

type GroupBy struct {
	GroupByList []Node
}

const (
	SetOpUnion     = SetOperation("UNION")
	SetOpIntersect = SetOperation("INTERSECT")
	SetOpExcept    = SetOperation("EXCEPT")
)

func (*Select) iNode()             {}
func (*ValueClause) iNode()        {}
func (*CreateTable) iNode()        {}
func (*Alter) iNode()              {}
func (*Cluster) iNode()            {}
func (*VacuumStmt) iNode()         {}
func (*Drop) iNode()               {}
func (*DropTable) iNode()          {}
func (*Truncate) iNode()           {}
func (*LockStmt) iNode()           {}
func (*CreateIndex) iNode()        {}
func (*CreateRole) iNode()         {}
func (*CreateDatabase) iNode()     {}
func (*Insert) iNode()             {}
func (*Delete) iNode()             {}
func (*Update) iNode()             {}
func (*VarValue) iNode()           {}
func (*VariableSetStmt) iNode()    {}
func (*VariableShowStmt) iNode()   {}
func (*SubLink) iNode()            {}
func (*CommonTableExpr) iNode()    {}
func (*TableElt) iNode()           {}
func (*CreateSchema) iNode()       {}
func (*CreateSequence) iNode()     {}
func (*CreateExtension) iNode()    {}
func (*AExprIn) iNode()            {}
func (*Grant) iNode()              {}
func (*DiscardStmt) iNode()        {}
func (*SubSelect) iNode()          {}
func (*DefineStmt) iNode()         {}
func (*CreateFunctionStmt) iNode() {}
func (*CreateType) iNode()         {}
func (*ExplainStmt) iNode()        {}
func (*GroupBy) iNode()            {}
func (*SelectLimit) iNode()        {}
func (*SortBy) iNode()             {}
func (*WindowDef) iNode()          {}

type TransactionStmtType int

const (
	TRANS_STMT_START             = TransactionStmtType(iota)
	TRANS_STMT_BEGIN             = TransactionStmtType(iota)
	TRANS_STMT_COMMIT            = TransactionStmtType(iota)
	TRANS_STMT_ROLLBACK          = TransactionStmtType(iota)
	TRANS_STMT_RELEASE           = TransactionStmtType(iota)
	TRANS_STMT_ROLLBACK_TO       = TransactionStmtType(iota)
	TRANS_STMT_SAVEPOINT         = TransactionStmtType(iota)
	TRANS_STMT_PREPARE           = TransactionStmtType(iota)
	TRANS_STMT_COMMIT_PREPARED   = TransactionStmtType(iota)
	TRANS_STMT_ROLLBACK_PREPARED = TransactionStmtType(iota)
)

type TransactionStmt struct {
	Kind          TransactionStmtType
	Name          string
	SavepointName string
	Gid           string
	Options       []TransactionModeItem
}

type TransactionModeItem int

const (
	TransactionIsolation     = TransactionModeItem(iota)
	TransactionReadOnly      = TransactionModeItem(iota)
	TransactionReadWrite     = TransactionModeItem(iota)
	TransactionDeferrable    = TransactionModeItem(iota)
	TransactionNotDeferrable = TransactionModeItem(iota)
)

func (*TransactionStmt) iNode() {}

type EmptyQuery struct{}

func (*EmptyQuery) iNode() {}

type Option struct {
	Name string
	Arg  Node
}

func (*Option) iNode() {
}

type Copy struct {
	TableRef FromClauseNode
	Where    Node
	IsFrom   bool
	SubStmt  Node
	Columns  []string
	Options  []Node
}

func (*Copy) iNode() {}

type ParamRef struct {
	Number int64
}

func (*ParamRef) iNode() {}

type PrepareStmt struct {
	Name      string
	Statement Node
	// QueryLoc is the location of the first token of the prepared
	// statement, i.e. of the query right after the AS keyword, or
	// ParseLocUnknown.
	QueryLoc ParseLoc
}

func (*PrepareStmt) iNode() {}

type ExecuteStmt struct {
	Name   string
	Params []Node
}

func (*ExecuteStmt) iNode() {}

type DeallocateStmt struct {
	Name string
}

func (*DeallocateStmt) iNode() {}

type FuncApplication struct {
	Name     string
	Args     []Node
	Distinct bool
	Over     Node
}

type WindowDef struct {
	Name            string
	RefName         string
	PartitionClause []Node
	OrderClause     []Node
}

func (*FuncApplication) iNode() {}
func (*ResTarget) iNode()       {}

type SVFOP_CURRENT_USER struct{}
type SVFOP_CURRENT_ROLE struct{}

func (*SVFOP_CURRENT_USER) iNode() {}
func (*SVFOP_CURRENT_ROLE) iNode() {}

type OnConflictClause struct {
	Action uint32
}

func (*OnConflictClause) iNode() {}

const (
	ONCONFLICT_UPDATE = iota + 1
	ONCONFLICT_NOTHING
)
