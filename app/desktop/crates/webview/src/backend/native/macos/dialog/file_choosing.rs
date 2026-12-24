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
        let what = panel_of(choice.kind);
        platform::on_next_turn(main_thread, move || {
            show(asked.take(), what, main_thread);
        });
        Ok(())
    }
}

fn show(
    answer: Option<ChosenFiles>,
    what: platform::OpenPanel,
    main_thread: MainThreadMarker,
) {
    let Some(answer) = answer else {
        return;
    };
    platform::open_panel(what, answer, main_thread);
}

fn panel_of(kind: ChoiceKind) -> platform::OpenPanel {
    match kind {
        ChoiceKind::Folder => platform::OpenPanel::Folder,
        ChoiceKind::File => platform::OpenPanel::File,
        ChoiceKind::Files => platform::OpenPanel::Files,
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn each_choice_opens_its_own_kind_of_panel() {
        let cases = [
            (ChoiceKind::Folder, platform::OpenPanel::Folder),
            (ChoiceKind::File, platform::OpenPanel::File),
            (ChoiceKind::Files, platform::OpenPanel::Files),
        ];
        for (kind, want) in cases {
            assert_eq!(panel_of(kind), want, "{kind:?}");
        }
    }
}
