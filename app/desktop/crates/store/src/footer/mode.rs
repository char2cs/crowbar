#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Mode {
    New,
    Import,
}

impl Mode {
    pub fn as_str(self) -> &'static str {
        match self {
            Self::New => "new",
            Self::Import => "import",
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn each_mode_names_itself_as_the_engine_expects() {
        assert_eq!(Mode::New.as_str(), "new");
        assert_eq!(Mode::Import.as_str(), "import");
    }
}
