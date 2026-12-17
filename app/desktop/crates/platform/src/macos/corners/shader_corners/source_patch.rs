pub(super) fn patched(
    source: &str,
    patch: &str,
) -> Option<String> {
    patch
        .split("\n@@")
        .skip(1)
        .try_fold(source.to_owned(), |source, hunk| with_hunk(&source, hunk))
}

fn with_hunk(
    source: &str,
    hunk: &str,
) -> Option<String> {
    let before = side(hunk, '+');
    let after = side(hunk, '-');
    (source.matches(&before).count() == 1).then(|| source.replacen(&before, &after, 1))
}

fn side(
    hunk: &str,
    dropped: char,
) -> String {
    let kept = hunk
        .lines()
        .skip(1)
        .filter(|line| !line.starts_with(dropped));
    kept.flat_map(|line| [line.get(1..).unwrap_or_default(), "\n"])
        .collect()
}

#[cfg(test)]
mod tests {
    use super::*;

    const PATCH: &str = "--- a\n+++ b\n@@ -1,3 +1,3 @@\n keep\n-round\n+smooth\n \n";

    #[test]
    fn a_hunk_applies_only_where_it_matches_exactly_once() {
        const CASES: [(&str, Option<&str>); 3] = [
            (
                "top\nkeep\nround\n\nend\n",
                Some("top\nkeep\nsmooth\n\nend\n"),
            ),
            ("top\nkeep\nsquare\n\n", None),
            ("keep\nround\n\nkeep\nround\n\n", None),
        ];
        for (source, expected) in CASES {
            assert_eq!(patched(source, PATCH).as_deref(), expected, "{source}");
        }
    }
}
