#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Mode {
    New,
    Import,
}

impl Mode {
    pub fn of(name: &str) -> Option<Self> {
        [Self::New, Self::Import]
            .into_iter()
            .find(|mode| mode.as_str() == name)
    }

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

    #[test]
    fn a_mode_is_found_by_its_name_and_an_unknown_name_is_none() {
        let cases = [
            ("new", Some(Mode::New)),
            ("import", Some(Mode::Import)),
            ("clone", None),
            ("", None),
            ("New", None),
        ];
        for (name, mode) in cases {
            assert_eq!(Mode::of(name), mode, "{name}");
        }
    }
}
