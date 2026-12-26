#[derive(Debug, Clone, PartialEq, Eq)]
pub enum Notice {
    Project,
}

impl Notice {
    pub fn text(&self) -> String {
        match self {
            Self::Project => "Couldn't load this space's chats".into(),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_text_names_the_space() {
        assert_eq!(Notice::Project.text(), "Couldn't load this space's chats");
    }
}
