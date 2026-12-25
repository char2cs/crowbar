#[derive(Debug, Clone, Copy)]
pub struct PageEdit<'a> {
    pub page: &'a str,
    pub text: &'a str,
    pub revision: u64,
}
