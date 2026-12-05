# Standalone diagram context

Project diagram compilation preserves the author's notation instead of requiring
an expression to be manually expanded inside each figure. The shared
`projectcore.CollectMathDefinitions` parser reads TeX and local style/class files.
It supports balanced, multiline `newcommand`, `renewcommand`, `providecommand`,
`DeclareRobustCommand`, `DeclareMathOperator` (including its starred form), and
simple undelimited `def` declarations. Required arguments and one optional
default argument retain their TeX semantics.

Each diagram receives only its referenced declarations and their transitive
dependencies, alongside the existing bounded color, TikZ style and library
context. Definitions inside the extracted figure remain in place and are not
predeclared a second time. Changing a used definition changes the compilation
input and cache identity; original diagram text and source locations are kept.
Zero-argument consumers use the same parser rather than a separate line-based
implementation.

This is a bounded declaration resolver, not a TeX interpreter. It does not
execute conditionals, dynamic control-sequence construction or delimited
parameter programs. File I/O and execution controls, invalid parameters, cyclic
dependencies, excessive nesting and oversized preambles are rejected. Arbitrary
project preambles are not forwarded to the worker. The normal document compiler
and source diagnostics remain authoritative for unsupported TeX programs.
