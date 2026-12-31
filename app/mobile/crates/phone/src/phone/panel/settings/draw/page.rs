mod control;
mod row;

use settings::{Block, ButtonSpec, EXTENSION_RECORDS, PageId, TitleControl};
use sheet::{Button, Page, Role, Section};

use crate::phone::panel::settings::draw::drawing::Drawing;
use crate::phone::panel::settings::draw::{extra, piece, record};
use crate::phone::panel::settings::opened::deed::Deed;

const LINE: &str = "\n";

pub(super) fn page(
    drawing: &mut Drawing<'_>,
    page: &settings::Page,
) -> Page {
    let state = drawing.state;
    let shown = |(index, _): &(usize, &Block)| state.block_visible_on(page.id(), *index);
    let is_drawn = |item: &(usize, &Block)| matches!(item.1, Block::Section(_)) || shown(item);
    let blocks: Vec<(usize, &Block)> = page.blocks().iter().enumerate().filter(is_drawn).collect();
    let (lead, rest) = lead(&blocks);
    let engine = state.engine_line(page).into_iter();
    let detail: Vec<String> = engine.chain(lead).collect();
    let switch = title_switch(drawing, page);
    let sections = rest
        .iter()
        .filter_map(|(index, block)| section(drawing, (page, *index), block));
    let sections: Vec<Section> = switch.into_iter().chain(sections).collect();
    let cards = page
        .cards()
        .map(|cards| extra::card::sections(drawing, cards));
    let sections = sections.into_iter().chain(cards.unwrap_or_default());
    Page {
        id: page.id().to_string(),
        title: state.page_label(page).to_owned(),
        detail: (!detail.is_empty()).then(|| detail.join(LINE)),
        sections: sections.collect(),
        buttons: buttons(drawing, page, rest),
    }
}

type Placed<'a> = (usize, &'a Block);

fn lead<'a, 'b>(blocks: &'b [Placed<'a>]) -> (Option<String>, &'b [Placed<'a>]) {
    match blocks {
        [(_, Block::Heading(heading)), rest @ ..] => (Some(heading.description().to_owned()), rest),
        all => (None, all),
    }
}

fn section(
    drawing: &mut Drawing<'_>,
    (page, index): (&settings::Page, usize),
    block: &Block,
) -> Option<Section> {
    let id = format!("{}:{index}", page.id());
    match block {
        Block::Section(section) => row::section(drawing, (page, &id), section),
        Block::List(list) => record::section(drawing, list),
        Block::Shortcuts(group) => Some(extra::shortcut::section(drawing, &id, group)),
        Block::Webview(view) => Some(extra::webview::section(drawing, view)),
        Block::Banner(banner) => record::banner(drawing, banner.source()),
        Block::Heading(heading) => Some(note(&id, heading.description())),
        Block::Empty(notice) => Some(note(&id, notice.title())),
        Block::Button(_) => None,
    }
}

fn note(
    id: &str,
    text: &str,
) -> Section {
    Section {
        detail: Some(text.to_owned()),
        ..piece::section(id, Vec::new())
    }
}

fn title_switch(
    drawing: &mut Drawing<'_>,
    page: &settings::Page,
) -> Option<Section> {
    let Some(TitleControl::ExtensionSwitch(extension)) = page.title_control() else {
        return None;
    };
    let extension = drawing.source.records.extension(extension)?;
    let row = record::switches(drawing, EXTENSION_RECORDS, &extension);
    let id = format!("{}:title", page.id());
    Some(piece::section(&id, vec![row]))
}

fn title_button(control: &TitleControl) -> Option<&ButtonSpec> {
    match control {
        TitleControl::Button(spec) => Some(spec),
        TitleControl::ExtensionSwitch(_) => None,
    }
}

fn buttons(
    drawing: &mut Drawing<'_>,
    page: &settings::Page,
    blocks: &[Placed<'_>],
) -> Vec<Button> {
    let title = page.title_control().and_then(title_button);
    let ends = blocks.iter().filter_map(|(_, block)| end_button(block));
    let specs = title.into_iter().chain(ends);
    specs
        .filter_map(|spec| button(drawing, page.id(), spec))
        .collect()
}

fn end_button(block: &Block) -> Option<&ButtonSpec> {
    match block {
        Block::Button(spec) => Some(spec),
        _ => None,
    }
}

fn button(
    drawing: &mut Drawing<'_>,
    page: &PageId,
    spec: &ButtonSpec,
) -> Option<Button> {
    if !drawing.state.button_visible(spec) {
        return None;
    }
    let deed = Deed::Button(Box::new(spec.clone()));
    let title = spec.label().to_owned();
    Some(Button {
        id: drawing.offer((page.as_str(), &title), deed),
        title,
        role: Role::Plain,
        enabled: drawing.state.button_enabled(spec),
    })
}

#[cfg(test)]
mod tests {
    use settings::Client;

    use crate::phone::panel::settings::test_support::{Room, backend, kind_of};

    type Case = (&'static str, &'static [&'static str]);

    const SPECIAL: [&str; 2] = ["root:mode", "root:theme"];

    const PAGES: &[Case] = &[
        ("hosts", &["hosts:studio=mark,open", "hosts:box=open"]),
        (
            "providers",
            &[
                "row:defaultPermissionLevel=select",
                "row:chatIsDefaultPresentation=switch",
            ],
        ),
        ("extensions", &[]),
        (
            "terminal",
            &[
                "row:terminalFontFamily=select",
                "row:terminalFontSize=number",
                "row:terminalLineHeight=number",
                "row:terminalLetterSpacing=number",
                "row:terminalScrollback=number",
                "row:terminalCursorStyle=select",
                "row:terminalCursorBlink=switch",
                "row:terminalCursorWidth=number",
            ],
        ),
        (
            "appearance",
            &[
                "row:iconTheme=select",
                "row:uiFontFamily=select",
                "row:headingFontFamily=select",
                "row:uiFontSize=number",
            ],
        ),
        ("general", &["row:buildReadout=switch"]),
        (
            "editor",
            &[
                "row:fontFamily=select",
                "row:fontSize=number",
                "row:editorLineHeight=number",
                "row:tabSize=number",
                "row:wordWrap=switch",
                "row:lineNumbers=switch",
                "row:renderWhitespace=select",
                "row:renderIndentGuides=switch",
                "row:semanticHighlighting=switch",
                "row:highlightOccurrences=switch",
                "row:maxOpenTabs=number",
                "row:autoSave=switch",
                "row:formatOnSave=switch",
                "row:autoCompletion=switch",
                "row:markdownFontSize=number",
            ],
        ),
        (
            "file-explorer",
            &[
                "row:fileTreeIndentSize=number",
                "row:fileTreeDensity=select",
                "row:compactFoldersInFileTree=switch",
                "row:showHiddenFilesInFileTree=switch",
                "row:showGitignoredFilesInFileTree=switch",
                "row:hiddenFilePatterns=texts",
                "row:hiddenDirectoryPatterns=texts",
            ],
        ),
        (
            "keybindings",
            &[
                "row:keybindingPreset=select",
                "shortcut:agent.newChat=readout",
            ],
        ),
        (
            "devices",
            &["row:deviceConnections=switch", "row:deviceListenAddress="],
        ),
        ("active-sessions", &[]),
    ];

    #[test]
    fn every_page_of_the_schema_shows_the_rows_a_finger_can_use() {
        let shortcuts = vec!["agent.newChat".to_owned()];
        let mut room = Room::open_on(Client::Touch { shortcuts }, backend());
        let doors = room.rows().into_iter().map(|row| row.id);
        let doors: Vec<String> = doors.filter(|id| !SPECIAL.contains(&id.as_str())).collect();
        assert_eq!(doors.len(), PAGES.len());
        for (door, (page, rows)) in doors.iter().zip(PAGES) {
            room.press(&format!("{door}/open"));
            assert_eq!(room.page().id, *page);
            let found: Vec<String> = room.rows().iter().map(told).collect();
            assert_eq!(found, *rows, "{page}");
            let page = (*page).to_owned();
            room.panel.hear(&sheet::Answer::LeavePage { page });
        }
    }

    fn told(row: &sheet::Row) -> String {
        let kinds: Vec<&str> = row.controls.iter().map(kind_of).collect();
        format!("{}={}", row.id, kinds.join(","))
    }
}
