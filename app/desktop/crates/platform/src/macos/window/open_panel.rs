use std::cell::Cell;
use std::path::PathBuf;

use block2::RcBlock;
use objc2::MainThreadMarker;
use objc2::rc::Retained;
use objc2_app_kit::{NSModalPanelWindowLevel, NSModalResponse, NSModalResponseOK, NSOpenPanel};

type Chosen = Box<dyn FnOnce(Vec<PathBuf>)>;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum OpenPanel {
    Folder,
    File,
    Files,
}

impl OpenPanel {
    fn folders(self) -> bool {
        self == Self::Folder
    }

    fn several(self) -> bool {
        self == Self::Files
    }
}

pub fn open_panel(
    what: OpenPanel,
    chosen: Chosen,
    main_thread: MainThreadMarker,
) -> Retained<NSOpenPanel> {
    let panel = NSOpenPanel::openPanel(main_thread);
    panel.setCanChooseDirectories(what.folders());
    panel.setCanChooseFiles(!what.folders());
    panel.setAllowsMultipleSelection(what.several());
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

#[cfg(feature = "appkit-probe")]
#[expect(unsafe_code, reason = "cancel takes an untyped sender")]
pub fn dismiss_panel(panel: &NSOpenPanel) {
    // SAFETY: cancel reads no sender.
    unsafe { panel.cancel(None) };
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

#[cfg(test)]
mod tests {
    use super::*;

    type Case = (OpenPanel, (bool, bool));

    const CASES: [Case; 3] = [
        (OpenPanel::Folder, (true, false)),
        (OpenPanel::File, (false, false)),
        (OpenPanel::Files, (false, true)),
    ];

    #[test]
    fn a_panel_chooses_folders_or_files_and_several_only_when_asked() {
        for (what, want) in CASES {
            assert_eq!((what.folders(), what.several()), want, "{what:?}");
        }
    }
}
