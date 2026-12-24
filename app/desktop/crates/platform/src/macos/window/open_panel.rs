use std::cell::Cell;
use std::path::PathBuf;

use block2::RcBlock;
use objc2::MainThreadMarker;
use objc2::rc::Retained;
use objc2_app_kit::{NSModalPanelWindowLevel, NSModalResponse, NSModalResponseOK, NSOpenPanel};

type Chosen = Box<dyn FnOnce(Vec<PathBuf>)>;

pub fn open_panel(
    (folders, several): (bool, bool),
    chosen: Chosen,
    main_thread: MainThreadMarker,
) -> Retained<NSOpenPanel> {
    let panel = NSOpenPanel::openPanel(main_thread);
    panel.setCanChooseDirectories(folders);
    panel.setCanChooseFiles(!folders);
    panel.setAllowsMultipleSelection(several);
    panel.setCanCreateDirectories(true);
    panel.setResolvesAliases(false);
    let asked = Retained::clone(&panel);
    let chosen = Cell::new(Some(chosen));
    let handler = RcBlock::new(move |response: NSModalResponse| {
        answer(&chosen, picked(&asked, response));
    });
    panel.beginWithCompletionHandler(&handler);
    panel.setLevel(NSModalPanelWindowLevel);
    panel
}

fn answer(
    chosen: &Cell<Option<Chosen>>,
    paths: Vec<PathBuf>,
) {
    if let Some(chosen) = chosen.take() {
        chosen(paths);
    }
}

fn picked(
    panel: &NSOpenPanel,
    response: NSModalResponse,
) -> Vec<PathBuf> {
    if response != NSModalResponseOK {
        return Vec::new();
    }
    let urls = panel.URLs().to_vec();
    urls.iter().filter_map(|url| url.to_file_path()).collect()
}
