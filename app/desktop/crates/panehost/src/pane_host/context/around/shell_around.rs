use protocol::{ShellFrame, ShellPart, Surroundings, VisibleHeight};

#[derive(Debug, Clone, Default, PartialEq)]
pub(crate) struct ShellAround {
    pub(crate) parts: Vec<ShellPart>,
    pub(crate) surroundings: Option<Surroundings>,
    pub(crate) visible_height: Option<VisibleHeight>,
}

impl ShellAround {
    pub(crate) fn frames(&self) -> Vec<ShellFrame> {
        let parts = (!self.parts.is_empty()).then(|| ShellFrame::ShellDraws {
            parts: self.parts.clone(),
        });
        let surroundings = self.surroundings.clone().map(ShellFrame::Surroundings);
        let visible_height = self.visible_height.map(ShellFrame::VisibleHeight);
        [parts, surroundings, visible_height]
            .into_iter()
            .flatten()
            .collect()
    }
}

#[cfg(test)]
mod tests {
    use protocol::SafeArea;

    use super::*;

    #[test]
    fn only_what_the_shell_has_said_becomes_a_frame() {
        let surroundings = Surroundings {
            safe_area: SafeArea::default(),
            traits: Vec::new(),
        };
        let parts = vec![ShellPart::Menu];
        let silent = ShellAround::default();
        let speaking = ShellAround {
            parts: parts.clone(),
            surroundings: Some(surroundings.clone()),
            visible_height: None,
        };
        let said = vec![
            ShellFrame::ShellDraws { parts },
            ShellFrame::Surroundings(surroundings),
        ];
        assert_eq!([silent.frames(), speaking.frames()], [vec![], said]);
    }
}
