FNR == 1 { mode = $0; next }
{
  n = split($0, f, " ")
  key = f[1] " " f[2]
  if (!(key in count)) order[++blocks] = key
  count[key] += f[n]
}
END {
  if (mode == "") exit 1
  print mode
  for (i = 1; i <= blocks; i++) print order[i], count[order[i]]
}
