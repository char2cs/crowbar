use settings::{Line, Record, Tone};

pub(crate) fn safe_mode(blamed: Option<&[String]>) -> Vec<Record> {
    let Some(blamed) = blamed else {
        return Vec::new();
    };
    let blame = Some(blamed)
        .filter(|blamed| !blamed.is_empty())
        .map_or_else(
            || "No extension is blamed.".to_owned(),
            |blamed| format!("Blamed for the crashes: {}", blamed.join(", ")),
        );
    vec![Record::new("safe-mode", "Safe mode").line(Line::plain(blame).toned(Tone::Warning))]
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_notice_exists_only_in_safe_mode_and_names_who_is_blamed() {
        assert_eq!(safe_mode(None).len(), 0);
        let named = safe_mode(Some(&["dw".to_owned(), "ci".to_owned()]));
        assert_eq!(named[0].lines()[0].text(), "Blamed for the crashes: dw, ci");
        assert_eq!(
            safe_mode(Some(&[]))[0].lines()[0].text(),
            "No extension is blamed."
        );
    }
}
