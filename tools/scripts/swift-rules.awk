function report(line, tag, msg) { printf "%s:%d: [%s] %s\n", file, line, tag, msg; bad = 1 }
function strip(s) { gsub(/\\"/, "", s); gsub(/"[^"]*"/, "\"\"", s); return s }
{
  raw = $0
  if (mode == "test") {
    if (raw ~ /^[ \t]*func test[A-Za-z0-9_]*\(/) ntests++
    tmp = raw; gsub(/allCases/, "", tmp)
    if (tmp ~ /for[ \t(].* in .*([Cc]ases|CASES|[Tt]able|[Vv]ectors)/ || tmp ~ /([Cc]ases|CASES|[Tt]able)\.forEach/ || tmp ~ /@Test\(.*arguments:/) table = 1
    if (raw ~ /Thread\.sleep|Task\.sleep|URLSession\.shared|homeDirectoryForCurrentUser|NSHomeDirectory|Process\(\)/) report(NR, "real-infra", "test touches real infrastructure: use an in-memory fake")
    next
  }
  if (raw ~ /^[ \t]*\/\//) next
  if (raw ~ /^[ \t]*@/ && raw !~ /(func|var|let|struct|class|enum) /) next
  s = strip(raw)
  i = index(s, "//")
  code = s
  if (i) code = substr(s, 1, i - 1)
  if (code ~ /try!|[ )]as!|fatalError\(|preconditionFailure\(|[^a-zA-Z_]print\(|[^a-zA-Z_]dump\(/) report(NR, "panic", "try!/as!/fatalError/preconditionFailure/print")
  if (code ~ /^(private |fileprivate |internal |public )?var / || code ~ /static var / || code ~ /static let shared/) report(NR, "global", "global mutable state or singleton")
  if (code ~ /func [A-Za-z_0-9]+(<[^>]*>)?\([^)]*: *Bool[ ,)=]/) report(NR, "bool-param", "Bool flag parameter; use an enum or two functions")
  if (code ~ /^(((public|open|internal|private|fileprivate|final|indirect) +)*)(struct|class|enum|actor|protocol) +[A-Za-z_]/) {
    t = code
    sub(/^((public|open|internal|private|fileprivate|final|indirect) +)*(struct|class|enum|actor|protocol) +/, "", t)
    match(t, /^[A-Za-z0-9_]+/)
    n++; names[n] = substr(t, 1, RLENGTH)
  }
}
END {
  if (mode == "test" && ntests > 2 && !table) report(1, "table-driven", ntests " test funcs and no cases table: one table, one behaviour per case")
  if (mode == "src") {
    if (n > 1) report(1, "multi-type", n " top-level types in one file: " names[1] ", " names[2] (n > 2 ? ", ..." : ""))
    if (n == 1 && names[1] != stem) report(1, "type-name", "type " names[1] " must live in " names[1] ".swift")
  }
  exit bad ? 1 : 0
}
