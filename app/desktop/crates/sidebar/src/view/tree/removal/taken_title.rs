#[must_use]
pub fn taken_title(titles: &[String]) -> String {
    let noun = match titles.len() {
        1 => "chat",
        _ => "chats",
    };
    format!("Also removed {} {noun}", titles.len())
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn one_chat_is_not_chats() {
        let titles = |count| vec!["Sync".to_owned(); count];
        assert_eq!(taken_title(&titles(1)), "Also removed 1 chat");
        assert_eq!(taken_title(&titles(2)), "Also removed 2 chats");
    }
}
