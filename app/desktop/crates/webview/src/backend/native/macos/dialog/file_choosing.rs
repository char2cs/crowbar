use std::cell::Cell;

use objc2::MainThreadMarker;

use crate::backend::desktop::file_choosing::{ChosenFiles, FileChoosing};
use crate::backend::native::macos::appkit_platform::AppkitPlatform;
use crate::dialog::chooser::{ChoiceKind, FileChoice};
use crate::error::Result;
use crate::hosted_page::view::ParentWindow;

impl FileChoosing for AppkitPlatform {
    fn choose_files(
        &self,
        _parent: ParentWindow,
        choice: FileChoice,
        answer: ChosenFiles,
    ) -> Result<()> {
        let main_thread = self.main_thread;
        let asked = Cell::new(Some(answer));
        let kinds = panel_kinds(choice.kind);
        platform::on_next_turn(main_thread, move || {
            show(asked.take(), kinds, main_thread);
        });
        Ok(())
    }
}

fn show(
    answer: Option<ChosenFiles>,
    kinds: (bool, bool),
    main_thread: MainThreadMarker,
) {
    let Some(answer) = answer else {
        return;
    };
    platform::open_panel(kinds, answer, main_thread);
}

fn panel_kinds(kind: ChoiceKind) -> (bool, bool) {
    (kind == ChoiceKind::Folder, kind == ChoiceKind::Files)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_panel_chooses_folders_or_files_and_several_only_when_asked() {
        let cases = [
            (ChoiceKind::Folder, (true, false)),
            (ChoiceKind::File, (false, false)),
            (ChoiceKind::Files, (false, true)),
        ];
        for (kind, want) in cases {
            assert_eq!(panel_kinds(kind), want, "{kind:?}");
        }
    }
}
