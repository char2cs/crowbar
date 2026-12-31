use store::DraftThread;

pub trait Composing {
    fn settled(
        &self,
        draft: DraftThread,
    ) -> DraftThread;

    fn outside_a_gone_folder(
        &self,
        draft: &DraftThread,
    ) -> Option<DraftThread>;

    fn follow_places(
        &self,
        wanted: Option<(&str, &DraftThread)>,
    );

    fn send_places_again(
        &self,
        pane: &str,
    );

    fn ask_places_again(
        &self,
        pane: &str,
    );

    fn extension_name(
        &self,
        space: &str,
        extension: &str,
    ) -> Option<String>;
}
