use sidebar::{
    ActiveSpace, CurrentChat, HostChoice, HostSpaces, PaneFocus, RowActions, SearchSource,
    SpaceActions, SpaceList,
};

pub trait Source:
    SpaceList
    + HostChoice
    + HostSpaces
    + ActiveSpace
    + CurrentChat
    + PaneFocus
    + RowActions
    + SpaceActions
    + SearchSource
{
}

impl<T> Source for T where
    T: SpaceList
        + HostChoice
        + HostSpaces
        + ActiveSpace
        + CurrentChat
        + PaneFocus
        + RowActions
        + SpaceActions
        + SearchSource
{
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::shell::{Shell, project};

    #[test]
    fn one_that_answers_every_question_is_a_source() {
        let shell = Shell::new(vec![(project("here", "home"), Vec::new())]);
        let source: &dyn Source = &shell;
        assert_eq!(source.projects().len(), 1);
        assert_eq!(source.search_spaces().len(), 1);
    }
}
