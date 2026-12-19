use store::extensions::ViewTarget;

pub(crate) trait ViewSource {
    fn thread_view(
        &self,
        chat: &str,
    ) -> Option<ViewTarget>;

    fn folder_view(
        &self,
        folder: &str,
    ) -> Option<ViewTarget>;
}
