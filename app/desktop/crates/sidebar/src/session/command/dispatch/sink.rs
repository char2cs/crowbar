use crate::error::Error;
use crate::session::command::Command;

pub trait Sink {
    fn dispatch(
        &self,
        command: Command,
    ) -> Result<(), Error>;
}
