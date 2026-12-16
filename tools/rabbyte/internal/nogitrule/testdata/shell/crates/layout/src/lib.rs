// Branch in a comment
pub struct Branch;
pub fn open<'a>(text: &'a str) -> &'a str {
    let _ = "Worktree in a string";
    let _ = r#"Rebase "raw""#;
    let _ = '\'';
    /* PullRequest /* nested */ still comment */
    text
}
pub fn rebase_all() {}
pub fn after_raw() -> ForkParentName {
    ForkParentName
}
