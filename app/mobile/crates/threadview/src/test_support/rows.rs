use sidebar::{Activity, Row, RowKind};

pub(crate) fn folder(
    id: &str,
    depth: u8,
    label: &str,
) -> Row {
    Row::new(id, RowKind::Folder, depth, label)
}

pub(crate) fn thread(
    id: &str,
    depth: u8,
    label: &str,
) -> Row {
    Row::new(id, RowKind::Chat, depth, label)
}

fn branch(
    id: &str,
    label: &str,
) -> Row {
    let mut row = folder(id, 1, label);
    row.owner = Some("git".to_owned());
    row.path = Some(format!("/work/{id}"));
    row
}

pub(crate) fn repository(
    id: &str,
    label: &str,
) -> Row {
    let mut row = folder(id, 0, label);
    row.owner = Some("git".to_owned());
    row.path = Some(format!("/work/{id}"));
    row.owned_root = true;
    row
}

pub(crate) fn home() -> Vec<Row> {
    vec![
        repository("crowbar", "crowbar"),
        branch("main", "main"),
        thread("drafts", 2, "Sync the drafts"),
        thread("stops", 3, "Why it stops"),
        folder("later", 2, "Later"),
        thread("dark", 3, "Dark mode"),
        branch("release", "release"),
        thread("notes", 2, "Release notes"),
        branch("old", "old"),
        folder("ideas", 0, "Ideas"),
        thread("game", 1, "A game"),
        thread("map", 1, "A map"),
        thread("locks", 0, "Lock files"),
    ]
}

pub(crate) fn working(
    rows: Vec<Row>,
    busy: &[&str],
) -> Vec<Row> {
    let mut rows = rows;
    rows.iter_mut()
        .filter(|row| busy.contains(&row.id.as_str()))
        .for_each(|row| row.activity = Activity::Working);
    rows
}
