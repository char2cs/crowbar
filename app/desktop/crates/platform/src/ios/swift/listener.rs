pub trait Listener {
    fn answer(
        &self,
        question: &str,
    ) -> Option<String>;

    fn hear(
        &self,
        message: &str,
    );
}
