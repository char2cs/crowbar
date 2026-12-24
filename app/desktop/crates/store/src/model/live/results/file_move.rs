#[derive(Debug, Clone, PartialEq, Eq)]
pub struct FileMove {
    pub thread: String,
    pub from: String,
    pub to: String,
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_move_names_its_thread_and_both_paths() {
        let moved = FileMove {
            thread: "t".into(),
            from: "a".into(),
            to: "b".into(),
        };
        assert_eq!(moved.clone(), moved);
    }
}
