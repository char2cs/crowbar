const LETTERS_THAT_PART: char = '\u{2e80}';

#[must_use]
pub fn pieces(label: &str) -> Vec<&str> {
    let next = label.chars().skip(1).chain([' ']);
    let ends = label.char_indices().zip(next);
    let ends = ends.filter(|((_, letter), next)| parts_after(*letter, *next));
    let ends = ends.map(|((at, letter), _)| at + letter.len_utf8());
    let ends: Vec<usize> = ends.chain([label.len()]).collect();
    let starts = std::iter::once(0).chain(ends.iter().copied());
    let pieces = starts.zip(ends.iter().copied());
    pieces
        .filter_map(|(start, end)| label.get(start..end))
        .filter(|piece| !piece.is_empty())
        .collect()
}

fn parts_after(
    letter: char,
    next: char,
) -> bool {
    let joins = matches!(letter, '-' | '/') && !next.is_ascii_digit();
    letter.is_whitespace() || joins || letter >= LETTERS_THAT_PART
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_name_breaks_where_a_line_may_end() {
        let cases: [(&str, &[&str]); 4] = [
            ("the lighthouse", &["the ", "lighthouse"]),
            ("fix/lock-file", &["fix/", "lock-", "file"]),
            ("step-12", &["step-12"]),
            ("灯台", &["灯", "台"]),
        ];
        for (label, wanted) in cases {
            assert_eq!(pieces(label), wanted, "{label}");
        }
    }
}
