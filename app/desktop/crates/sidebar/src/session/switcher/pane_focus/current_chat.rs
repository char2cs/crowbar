use crate::session::chats::RowId;

pub trait CurrentChat {
    fn current_chat(&self) -> Option<RowId> {
        None
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::DemoShell;

    #[test]
    fn a_source_with_no_panes_stands_on_no_chat() {
        assert_eq!(DemoShell::reference().current_chat(), None);
    }
}
