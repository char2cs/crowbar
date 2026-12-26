pub(super) fn space_name(folder: &str) -> Option<String> {
    folder
        .trim_end_matches(['/', '\\'])
        .rsplit(['/', '\\'])
        .next()
        .filter(|name| !name.is_empty())
        .map(str::to_owned)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_space_is_named_after_its_folder() {
        const CASES: &[(&str, Option<&str>)] = &[
            ("/home/me/code", Some("code")),
            ("/home/me/code/", Some("code")),
            ("C:\\work\\app", Some("app")),
            ("/", None),
            ("", None),
        ];
        for &(folder, expected) in CASES {
            assert_eq!(space_name(folder).as_deref(), expected, "{folder:?}");
        }
    }
}
