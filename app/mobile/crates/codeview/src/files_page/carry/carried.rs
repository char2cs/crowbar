use gpui::{Pixels, Point, Task};
use sidebar::{Command, DropSpot, FileDrop, FileMove};

#[derive(Debug)]
pub(crate) struct Carried {
    pub(super) at: Point<Pixels>,
    pub(super) unfolding: Option<Task<()>>,
    chat: Option<String>,
    file: FileMove,
    target: Option<FileDrop>,
}

impl Carried {
    pub(super) fn new(
        file: FileMove,
        chat: Option<String>,
        at: Point<Pixels>,
    ) -> Self {
        Self {
            at,
            unfolding: None,
            chat,
            file,
            target: None,
        }
    }

    pub(crate) fn path(&self) -> &str {
        self.file.path()
    }

    pub(crate) fn target(&self) -> Option<&FileDrop> {
        self.target.as_ref()
    }

    pub(super) fn is_from(
        &self,
        chat: Option<&str>,
    ) -> bool {
        self.chat.as_deref() == chat
    }

    pub(super) fn turns_to(
        &mut self,
        spot: Option<DropSpot>,
    ) -> bool {
        let target = spot.and_then(|spot| self.file.onto(spot));
        let is_new = target != self.target;
        self.target = target;
        is_new
    }

    pub(super) fn command(&self) -> Option<Command> {
        self.file.command(self.target.as_ref()?)
    }
}

#[cfg(test)]
mod tests {
    use sidebar::{Expansion, FileKind};

    use super::*;

    const FOLDER: FileKind = FileKind::Directory(Expansion::Expanded);

    fn onto(path: &str) -> DropSpot {
        DropSpot::Row {
            path: path.to_owned(),
            kind: FOLDER,
        }
    }

    #[test]
    fn a_folder_goes_into_another_and_never_into_itself() {
        let file = FileMove::new("src", FOLDER);
        let mut carried = Carried::new(file, None, Point::default());
        for (path, goes) in [("docs", true), ("src/deep", false), ("src", false)] {
            carried.turns_to(Some(onto(path)));
            assert_eq!(carried.command().is_some(), goes, "{path}");
        }
        carried.turns_to(Some(DropSpot::Root));
        assert!(carried.command().is_none(), "it lies there already");
    }
}
