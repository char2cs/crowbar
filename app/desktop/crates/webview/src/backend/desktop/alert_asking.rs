use crate::dialog::alert::AlertRequest;
use crate::error::Result;
use crate::hosted_page::view::ParentWindow;

pub type ChosenButton = Box<dyn FnOnce(Option<usize>) + Send + 'static>;

pub trait AlertAsking {
    fn ask_alert(
        &self,
        parent: ParentWindow,
        request: AlertRequest,
        answer: ChosenButton,
    ) -> Result<()>;

    fn dismiss_alerts(
        &self,
        parent: ParentWindow,
    ) -> Result<()>;

    fn raise_alert(
        &self,
        parent: ParentWindow,
    ) -> Result<()>;
}
