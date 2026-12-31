use crate::explorer::menu::menu_lines::{FileEntry, MenuLines};
use crate::explorer::{CopyNote, FolderWrites, MenuScope};
use crate::session::{ClipMode, Command, FileKind, Intent, NewEntry, PathText};

type Of<'a> = (&'a str, FileKind);

const ENV_TEMPLATES: [(&str, &str); 3] = [
    ("Create .env.example", ".env.example"),
    ("Create .env.local", ".env.local"),
    ("Create .env.development", ".env.development"),
];

fn directory_items(
    lines: &mut MenuLines,
    (path, scope): (&str, &MenuScope),
) {
    let own = || path.to_owned();
    if scope.writes == FolderWrites::Allowed {
        let create = |entry| Intent::StartFileCreate { dir: own(), entry };
        lines.run("New File", create(NewEntry::File));
        lines.run("New Folder", create(NewEntry::Folder));
        let upload = Command::UploadFile { path: own() };
        lines.send("Upload File", upload);
    }
    let refresh = Command::RefreshDirectory { path: own() };
    lines.send("Refresh", refresh);
    let open_all = Command::OpenAllFiles { path: own() };
    lines.send("Open All Files", open_all);
    let collapse = Command::CollapseDirectory { path: own() };
    lines.send("Collapse All", collapse);
    let terminal = Command::OpenTerminalAt { path: own() };
    lines.send("Open in Terminal", terminal);
    if scope.can_generate_image {
        let generate = Command::GenerateImage { path: own() };
        lines.send("Generate Image", generate);
    }
    lines.rule();
}

fn is_env_file(name: &str) -> bool {
    let name = name.trim().to_lowercase();
    name == ".env" || name.starts_with(".env.")
}

fn env_templates(
    lines: &mut MenuLines,
    path: &str,
) {
    lines.rule();
    for (label, target) in ENV_TEMPLATES {
        lines.send(label, env_template(path, target));
    }
}

fn env_template(
    path: &str,
    target: &str,
) -> Command {
    Command::CreateEnvTemplate {
        path: path.to_owned(),
        target: target.to_owned(),
    }
}

fn leaf_items(
    lines: &mut MenuLines,
    (path, scope): (&str, &MenuScope),
) {
    let own = || path.to_owned();
    lines.send("Open", Command::OpenFile(own()));
    let content = Command::CopyFileContent { path: own() };
    lines.send("Copy Content", content);
    let is_env = is_env_file(PathText::new(path).base());
    if is_env && scope.writes == FolderWrites::Allowed {
        env_templates(lines, path);
    }
    lines.run("Properties", Intent::ShowProperties(own()));
    lines.rule();
}

fn relative(path: &str) -> String {
    if path.is_empty() {
        return ".".to_owned();
    }
    path.to_owned()
}

fn shared_items(
    lines: &mut MenuLines,
    (path, scope): (&str, &MenuScope),
) {
    let absolute = PathText::new(path).absolute(scope.root.as_deref());
    lines.copy("Copy Path", (absolute, CopyNote::Path));
    let relative = relative(path);
    lines.copy("Copy Relative Path", (relative, CopyNote::RelativePath));
    let reveal = Command::RevealFile {
        path: path.to_owned(),
    };
    if scope.local {
        lines.send("Reveal in Finder", reveal);
    }
    staging_items(lines, (path, scope));
}

fn staging_items(
    lines: &mut MenuLines,
    (path, scope): (&str, &MenuScope),
) {
    let stage = |mode| Intent::StageFile {
        path: path.to_owned(),
        mode,
    };
    lines.run("Copy", stage(ClipMode::Copy));
    if scope.writes == FolderWrites::Allowed {
        lines.run("Cut", stage(ClipMode::Cut));
    }
    let remove = Command::RemoveFolderFromWorkspace {
        path: path.to_owned(),
    };
    if scope.answers.can_remove_folder(path) {
        lines.send("Remove From Workspace", remove);
    }
}

fn management_items(
    lines: &mut MenuLines,
    (path, kind): Of<'_>,
) {
    let own = || path.to_owned();
    let is_dir = matches!(kind, FileKind::Directory(_));
    let duplicate = Command::DuplicateFile { path: own() };
    lines.send("Duplicate", duplicate);
    let rename = Intent::StartFileRename(own());
    lines.run("Rename", rename);
    lines.rule();
    let delete = Intent::RequestFileDelete {
        path: own(),
        is_dir,
    };
    lines.run("Delete", delete);
}

pub fn file_items(
    (path, kind): Of<'_>,
    scope: &MenuScope,
) -> Vec<Option<FileEntry>> {
    let mut lines = MenuLines::default();
    match kind {
        FileKind::Directory(_) => directory_items(&mut lines, (path, scope)),
        FileKind::File | FileKind::Unreadable => leaf_items(&mut lines, (path, scope)),
    }
    shared_items(&mut lines, (path, scope));
    let writable_entry = !path.is_empty() && scope.writes == FolderWrites::Allowed;
    if writable_entry {
        management_items(&mut lines, (path, kind));
    }
    lines.retain_served(&scope.answers);
    lines.0
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use super::*;
    use crate::explorer::{FileAction, ShellAnswers};
    use crate::session::{Command as Cmd, Expansion, Source};
    use crate::test_support::DemoShell;

    fn entry(
        kind: FileKind,
        path: &str,
    ) -> Of<'_> {
        (path, kind)
    }

    fn scope() -> MenuScope {
        MenuScope {
            root: Some("/work".into()),
            chat: None,
            local: true,
            writes: FolderWrites::Allowed,
            can_generate_image: false,
            answers: ShellAnswers::default(),
        }
    }

    fn labels(
        entry: Of<'_>,
        scope: &MenuScope,
    ) -> Vec<&'static str> {
        file_items(entry, scope)
            .iter()
            .map(|item| item.as_ref().map_or("-", |(label, _)| *label))
            .collect()
    }

    fn directory(path: &str) -> Of<'_> {
        entry(FileKind::Directory(Expansion::Collapsed), path)
    }

    #[test]
    fn a_file_lists_develops_entries_with_its_rules_after_properties_and_before_delete() {
        assert_eq!(
            labels(entry(FileKind::File, "src/a.rs"), &scope()),
            [
                "Open",
                "Copy Content",
                "Properties",
                "-",
                "Copy Path",
                "Copy Relative Path",
                "Reveal in Finder",
                "Copy",
                "Cut",
                "Duplicate",
                "Rename",
                "-",
                "Delete",
            ]
        );
    }

    #[test]
    fn a_directory_lists_creation_navigation_paths_and_management() {
        assert_eq!(
            labels(directory("src"), &scope()),
            [
                "New File",
                "New Folder",
                "Upload File",
                "Refresh",
                "Open All Files",
                "Collapse All",
                "Open in Terminal",
                "-",
                "Copy Path",
                "Copy Relative Path",
                "Reveal in Finder",
                "Copy",
                "Cut",
                "Duplicate",
                "Rename",
                "-",
                "Delete",
            ]
        );
    }

    #[test]
    fn a_locked_folder_offers_nothing_that_writes_in_it() {
        let cases: [(Of<'static>, &[&str]); 2] = [
            (
                directory("src"),
                &[
                    "Refresh",
                    "Open All Files",
                    "Collapse All",
                    "Open in Terminal",
                    "-",
                    "Copy Path",
                    "Copy Relative Path",
                    "Reveal in Finder",
                    "Copy",
                ],
            ),
            (
                entry(FileKind::File, "app/.env"),
                &[
                    "Open",
                    "Copy Content",
                    "Properties",
                    "-",
                    "Copy Path",
                    "Copy Relative Path",
                    "Reveal in Finder",
                    "Copy",
                ],
            ),
        ];
        let locked = MenuScope {
            writes: FolderWrites::Locked,
            ..scope()
        };
        for (entry, wanted) in cases {
            assert_eq!(labels(entry, &locked), wanted, "{}", entry.0);
        }
    }

    #[test]
    fn the_workspace_root_drops_management_and_offers_no_folder_picker_as_develops_sidebar() {
        let root = labels(directory(""), &scope());
        assert!(!root.contains(&"Add Folder to Workspace"));
        assert!(!root.contains(&"Rename") && !root.contains(&"Delete"));
    }

    #[test]
    fn a_remote_workspace_has_no_file_manager_and_a_handler_adds_image_generation() {
        let remote = MenuScope {
            local: false,
            can_generate_image: true,
            ..scope()
        };
        let items = labels(directory("src"), &remote);
        assert!(!items.contains(&"Reveal in Finder"));
        assert!(items.contains(&"Generate Image"));
    }

    #[test]
    fn an_env_file_offers_the_three_templates() {
        let env = entry(FileKind::File, "app/.env");
        let items = labels(env, &scope());
        for label in [
            "Create .env.example",
            "Create .env.local",
            "Create .env.development",
        ] {
            assert!(items.contains(&label), "{label}");
        }
        assert!(!labels(entry(FileKind::File, "a.rs"), &scope()).contains(&"Create .env.local"));
    }

    fn action_of(
        entry: Of<'_>,
        label: &str,
    ) -> Option<FileAction> {
        file_items(entry, &scope())
            .into_iter()
            .flatten()
            .find(|(name, _)| *name == label)
            .map(|(_, action)| action)
    }

    #[test]
    fn entries_carry_the_path_and_the_kind_of_the_row() {
        let file = entry(FileKind::File, "src/a.rs");
        let cases = [
            (
                "Copy Path",
                FileAction::CopyText("/work/src/a.rs".into(), CopyNote::Path),
            ),
            (
                "Copy Relative Path",
                FileAction::CopyText("src/a.rs".into(), CopyNote::RelativePath),
            ),
            (
                "Delete",
                FileAction::Do(Intent::RequestFileDelete {
                    path: "src/a.rs".into(),
                    is_dir: false,
                }),
            ),
            (
                "Properties",
                FileAction::Do(Intent::ShowProperties("src/a.rs".into())),
            ),
            (
                "Reveal in Finder",
                FileAction::Do(Intent::Send(Command::RevealFile {
                    path: "src/a.rs".into(),
                })),
            ),
        ];
        for (label, want) in cases {
            assert_eq!(action_of(file, label), Some(want), "{label}");
        }
        assert_eq!(
            action_of(directory("src"), "Delete"),
            Some(FileAction::Do(Intent::RequestFileDelete {
                path: "src".into(),
                is_dir: true,
            }))
        );
    }

    #[test]
    fn the_root_copies_its_own_folder_and_a_dot() {
        let root = directory("");
        assert_eq!(
            action_of(root, "Copy Path"),
            Some(FileAction::CopyText("/work".into(), CopyNote::Path))
        );
        assert_eq!(
            action_of(root, "Copy Relative Path"),
            Some(FileAction::CopyText(".".into(), CopyNote::RelativePath))
        );
    }

    fn asked(data: DemoShell) -> MenuScope {
        let data: Rc<dyn Source> = Rc::new(data);
        MenuScope {
            answers: ShellAnswers::of(&data),
            ..scope()
        }
    }

    #[test]
    fn entries_the_shell_does_not_serve_are_hidden_with_their_separators() {
        let refresh = Cmd::RefreshDirectory { path: "src".into() };
        let declined = asked(DemoShell::reference().refusing(refresh));
        let items = labels(directory("src"), &declined);
        assert!(!items.contains(&"Refresh"));
        assert!(items.contains(&"Open All Files"));
        let create = Cmd::CreateFile {
            path: String::new(),
        };
        let read_only = asked(DemoShell::reference().refusing(create));
        assert!(!labels(directory("src"), &read_only).contains(&"New File"));
        assert_eq!(
            labels(directory("src"), &asked(DemoShell::reference()))[0],
            "New File"
        );
    }

    #[test]
    fn a_folder_of_a_multi_folder_workspace_can_be_removed_from_it() {
        let several = asked(DemoShell::reference().with_removable_folder("src"));
        assert!(labels(directory("src"), &several).contains(&"Remove From Workspace"));
        assert!(!labels(directory("src"), &scope()).contains(&"Remove From Workspace"));
    }
}
