const CONFIRM_ABOVE: usize = 100;

#[derive(Debug, PartialEq, Eq)]
pub enum OpenAll {
    Nothing,
    Now(Vec<String>),
    Ask(Vec<String>),
}

impl OpenAll {
    pub fn of(mut files: Vec<String>) -> Self {
        files.dedup();
        if files.is_empty() {
            return Self::Nothing;
        }
        if files.len() > CONFIRM_ABOVE {
            return Self::Ask(files);
        }
        Self::Now(files)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn files(count: usize) -> Vec<String> {
        (0..count).map(|index| format!("f{index:03}")).collect()
    }

    #[test]
    fn only_a_large_directory_is_asked_about() {
        assert_eq!(OpenAll::of(Vec::new()), OpenAll::Nothing);
        assert_eq!(OpenAll::of(files(1)), OpenAll::Now(files(1)));
        assert_eq!(OpenAll::of(files(100)), OpenAll::Now(files(100)));
        assert_eq!(OpenAll::of(files(101)), OpenAll::Ask(files(101)));
    }

    #[test]
    fn a_repeated_neighbour_is_opened_once() {
        let twice = vec!["a".to_owned(), "a".to_owned()];
        assert_eq!(OpenAll::of(twice), OpenAll::Now(vec!["a".to_owned()]));
    }
}
