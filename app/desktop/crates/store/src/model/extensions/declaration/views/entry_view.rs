use keymap::Opens;
use serde::Deserialize;
use slotview::SpaceAction;

use crate::extensions::declaration::declared::command::action_decl::ActionDecl;
use crate::extensions::declaration::declared::command::command_decl::CommandDecl;
use crate::extensions::declaration::declared::command::opens_decl::OpensDecl;
use crate::extensions::declaration::declared::command::shortcut_decl::ShortcutDecl;
use crate::extensions::declaration::declared::content::attachment_type_decl::AttachmentTypeDecl;
use crate::extensions::declaration::declared::content::block_renderer_decl::BlockRendererDecl;
use crate::extensions::declaration::declared::flow::flow_decl::FlowDecl;
use crate::extensions::declaration::declared::surface::folders_decl::FoldersDecl;
use crate::extensions::declaration::declared::surface::sidebar_decl::SidebarDecl;
use crate::extensions::declaration::declared::surface::view_decl::ViewDecl;
use crate::extensions::declaration::modal::modal_decl::ModalDecl;
use crate::extensions::declaration::views::placement::ide_tab::IdeTab;
use crate::extensions::declaration::views::row::Row;
use crate::model::wire;

pub(crate) const ROW_SURFACE: &str = "row";

pub(crate) const SPACE_SURFACE: &str = "space";

pub(crate) fn shell_opens(
    entries: &[EntryView],
    (extension, action): (&str, &str),
    surface: &str,
) -> Option<Opens> {
    entries
        .iter()
        .filter(|entry| entry.id == extension)
        .flat_map(|entry| &entry.actions)
        .filter(|decl| decl.id == action && decl.surface == surface)
        .find_map(|decl| decl.opens.as_ref().and_then(OpensDecl::shell))
}

#[derive(Debug, Clone, Default, PartialEq, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct EntryView {
    pub id: String,
    #[serde(default)]
    pub name: String,
    #[serde(default)]
    pub ui_digest: String,
    #[serde(default)]
    pub install_id: String,
    #[serde(default, deserialize_with = "wire::list")]
    pub ide_tabs: Vec<IdeTab>,
    #[serde(default, deserialize_with = "wire::list")]
    pub views: Vec<ViewDecl>,
    #[serde(default, deserialize_with = "wire::list")]
    pub modals: Vec<ModalDecl>,
    #[serde(default, deserialize_with = "wire::list")]
    pub commands: Vec<CommandDecl>,
    #[serde(default, deserialize_with = "wire::list")]
    pub actions: Vec<ActionDecl>,
    #[serde(default)]
    pub slots: Vec<String>,
    #[serde(default)]
    pub folders: FoldersDecl,
    #[serde(default, deserialize_with = "wire::list")]
    pub sidebars: Vec<SidebarDecl>,
    #[serde(default, deserialize_with = "wire::list")]
    pub attachment_types: Vec<AttachmentTypeDecl>,
    #[serde(default, deserialize_with = "wire::list")]
    pub block_renderers: Vec<BlockRendererDecl>,
    #[serde(default, deserialize_with = "wire::list")]
    pub flows: Vec<FlowDecl>,
    #[serde(default, deserialize_with = "wire::list")]
    pub shortcuts: Vec<ShortcutDecl>,
}

impl EntryView {
    pub fn space_items(
        &self,
        name: &str,
    ) -> Vec<SpaceAction> {
        self.actions
            .iter()
            .filter_map(|action| action.space_item((&self.id, name)))
            .collect()
    }

    pub(crate) fn enabled_in(
        &self,
        rows: &[Row],
    ) -> bool {
        rows.iter().any(|row| row.id == self.id && row.enabled())
    }

    #[must_use]
    pub fn menu_item_ids(&self) -> Vec<String> {
        self.actions
            .iter()
            .filter(|action| action.placement == "menu")
            .map(|action| action.id.clone())
            .collect()
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    const ENTRY: &str = r#"{
        "id":"git","name":"Git","uiDigest":"sha256:ab","installId":"i-7",
        "ideTabs":[{"id":"review","title":"Review","icon":"git","entry":"ui/index.html#review","when":["thread"]}],
        "views":[{"id":"v","entry":"ui/v.html","for":"folder"}],
        "modals":[{"id":"m","title":"M","entry":"ui/m.html","size":"md","params":["thread"]}],
        "commands":[{"id":"git.openReview","title":"Open review","opens":{"ideTab":"review","newThread":{"mode":"chat"}}}],
        "actions":[{"id":"a","surface":"row","hold":true,"input":{"directory":{"title":"T","submit":"Go"}},"confirm":{"title":"Sure?","destructive":true}}],
        "slots":["row.subtitle"],
        "folders":{"owner":true,"rename":"git.rename","icon":"git.change-icon","iconSources":[{"id":"forge","label":"GitHub","icon":"star"}],"remove":"git.remove"},
        "sidebars":[{"id":"changes","title":"Changes","icon":"git-branch","entry":"ui/changes.html"}],
        "attachmentTypes":[{"id":"drawing","title":"Drawing","icon":"pencil","mime":["image/svg+xml"],"open":"draw.open"}],
        "blockRenderers":[{"lang":"drawing","entry":"ui/block.html"}]
    }"#;

    #[test]
    fn only_menu_placed_actions_are_menu_items() {
        let cases = [
            (
                r#"{"id":"git","actions":[{"id":"git.lock","placement":"menu"},{"id":"git.hover","placement":"hover"},{"id":"bare"}]}"#,
                vec!["git.lock"],
            ),
            (r#"{"id":"plain"}"#, vec![]),
        ];
        for (json, expected) in cases {
            let entry: EntryView = serde_json::from_str(json).unwrap();
            assert_eq!(entry.menu_item_ids(), expected, "{json}");
        }
    }

    #[test]
    fn an_entry_decodes_every_contribution_kind() {
        let entry: EntryView = serde_json::from_str(ENTRY).unwrap();
        assert_eq!(entry.install_id, "i-7");
        assert_eq!(entry.ide_tabs.len(), 1);
        assert_eq!(
            entry.views.first().map(|view| view.applies_to.as_str()),
            Some("folder")
        );
        assert_eq!(
            entry.modals.first().map(|modal| modal.params.len()),
            Some(1)
        );
        let opens = entry
            .commands
            .first()
            .and_then(|command| command.opens.as_ref());
        assert_eq!(opens.map(|opens| opens.ide_tab.as_str()), Some("review"));
        let action = entry.actions.first().unwrap();
        assert!(action.hold && !action.retry);
        assert_eq!(
            action
                .input
                .as_ref()
                .and_then(|input| input.directory.as_ref())
                .map(|directory| directory.submit.as_str()),
            Some("Go")
        );
        assert_eq!(
            action.confirm.as_ref().map(|confirm| confirm.destructive),
            Some(true)
        );
        assert_eq!(entry.slots, ["row.subtitle"]);
    }

    #[test]
    fn an_entry_decodes_its_folders_declaration() {
        let entry: EntryView = serde_json::from_str(ENTRY).unwrap();
        let folders = &entry.folders;
        assert!(folders.owner);
        assert_eq!(
            (folders.icon.as_deref(), folders.remove.as_deref()),
            (Some("git.change-icon"), Some("git.remove"))
        );
        assert_eq!(folders.icon_sources.len(), 1);
        assert_eq!(folders.icon_sources[0].label, "GitHub");
    }

    #[test]
    fn an_entry_decodes_its_attachment_types_and_block_renderers() {
        let entry: EntryView = serde_json::from_str(ENTRY).unwrap();
        let attachment = entry.attachment_types.first().unwrap();
        assert_eq!(
            (
                attachment.id.as_str(),
                attachment.title.as_str(),
                attachment.icon.as_str(),
                attachment.mime.as_slice(),
                attachment.open.as_str()
            ),
            (
                "drawing",
                "Drawing",
                "pencil",
                ["image/svg+xml".to_owned()].as_slice(),
                "draw.open"
            )
        );
        let renderer = entry.block_renderers.first().unwrap();
        assert_eq!(
            (renderer.lang.as_str(), renderer.entry.as_str()),
            ("drawing", "ui/block.html")
        );
    }

    #[test]
    fn an_entry_decodes_its_sidebar_panels() {
        let entry: EntryView = serde_json::from_str(ENTRY).unwrap();
        let sidebar = entry.sidebars.first().unwrap();
        assert_eq!(
            (
                sidebar.id.as_str(),
                sidebar.title.as_str(),
                sidebar.icon.as_str(),
                sidebar.entry.as_str()
            ),
            ("changes", "Changes", "git-branch", "ui/changes.html")
        );
    }

    const DECLARED: &str = r#"{
        "id":"dw",
        "flows":[
            {"id":"new-workflow","question":"What should happen?","badge":{"icon":"tree-structure","label":"New workflow"},"submit":true},
            {"id":"change-workflow","question":"What should change?"}
        ],
        "shortcuts":[{"when":["folder","own-thread"],"show":["workflows.file","tabs.newTerminal"]}],
        "ideTabs":[{"id":"drawing","icon":"<svg/>","when":["own-thread"],"fixed":true,"narrow":"below"}],
        "views":[{"id":"page","for":"folder","pageShare":60,"narrow":"below"}],
        "commands":[{"id":"workflows.log","icon":"ui/icons/log.svg","when":["folder"],"opens":{"command":"tabs.newTerminal"}}],
        "actions":[{"id":"workflows.new","surface":"new-thread","opens":{"newThread":{"flow":"new-workflow"}}}]
    }"#;

    type Flow<'a> = (&'a str, &'a str, Option<&'a str>, bool);

    #[test]
    fn an_entry_decodes_its_flows_and_shortcuts() {
        let entry: EntryView = serde_json::from_str(DECLARED).unwrap();
        let flows: Vec<Flow<'_>> = entry
            .flows
            .iter()
            .map(|flow| {
                let badge = flow.badge.as_ref().map(|badge| badge.label.as_str());
                (flow.id.as_str(), flow.question.as_str(), badge, flow.submit)
            })
            .collect();
        assert_eq!(
            flows,
            [
                (
                    "new-workflow",
                    "What should happen?",
                    Some("New workflow"),
                    true
                ),
                ("change-workflow", "What should change?", None, false),
            ]
        );
        let shortcut = entry.shortcuts.first().unwrap();
        assert_eq!(shortcut.show, ["workflows.file", "tabs.newTerminal"]);
        assert!(shortcut.when.on_folders() && !shortcut.when.in_threads());
    }

    #[test]
    fn an_entry_decodes_what_tabs_pages_and_commands_newly_say() {
        let entry: EntryView = serde_json::from_str(DECLARED).unwrap();
        let tab = entry.ide_tabs.first().unwrap();
        assert_eq!(
            (tab.fixed, tab.narrow.as_str(), tab.icon.as_str()),
            (true, "below", "<svg/>")
        );
        let view = entry.views.first().unwrap();
        assert_eq!((view.page_share, view.narrow.as_str()), (Some(60), "below"));
        let command = entry.commands.first().unwrap();
        let opens = command.opens.as_ref().map(|opens| opens.command.as_str());
        assert_eq!(
            (command.icon.as_str(), opens),
            ("ui/icons/log.svg", Some("tabs.newTerminal"))
        );
        let action = entry.actions.first().unwrap();
        let new_thread = action
            .opens
            .as_ref()
            .and_then(|opens| opens.new_thread.as_ref());
        assert_eq!(
            (
                action.surface.as_str(),
                new_thread.map(|opens| opens.flow.as_str())
            ),
            ("new-thread", Some("new-workflow"))
        );
    }

    #[test]
    fn what_cannot_be_read_is_left_out_and_the_rest_stays() {
        let cases = [
            (
                r#"{"id":"x","ideTabs":null,"flows":null,"shortcuts":null}"#,
                0,
            ),
            (r#"{"id":"x","ideTabs":{"a":1}}"#, 0),
            (
                r#"{"id":"x","ideTabs":[{"title":"no id"},{"id":"kept"}]}"#,
                1,
            ),
            (
                r#"{"id":"x","ideTabs":[7,{"id":"kept","fixed":"yes"},{"id":"other"}]}"#,
                1,
            ),
        ];
        for (json, kept) in cases {
            let entry: EntryView = serde_json::from_str(json).unwrap();
            assert_eq!(entry.ide_tabs.len(), kept, "{json}");
        }
    }

    #[test]
    fn an_entry_with_only_an_id_decodes_empty() {
        let entry: EntryView = serde_json::from_str(r#"{"id":"x"}"#).unwrap();
        assert!(
            entry.ide_tabs.is_empty()
                && entry.sidebars.is_empty()
                && entry.actions.is_empty()
                && entry.name.is_empty()
                && entry.attachment_types.is_empty()
                && entry.block_renderers.is_empty()
        );
        assert_eq!(entry.folders, FoldersDecl::default());
    }
}
