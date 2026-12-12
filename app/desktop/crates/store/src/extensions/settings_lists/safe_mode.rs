use settings::{Line, Record, Tone};

pub(crate) fn safe_mode(
    active: bool,
    blamed: &[String],
) -> Vec<Record> {
    if !active {
        return Vec::new();
    }
    let blame = match blamed.is_empty() {
        true => "No extension is blamed.".to_owned(),
        false => format!("Blamed for the crashes: {}", blamed.join(", ")),
    };
    vec![Record::new("safe-mode", "Safe mode").line(Line::plain(blame).toned(Tone::Warning))]
}
