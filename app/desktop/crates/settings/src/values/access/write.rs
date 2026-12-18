use crate::values::entry::Key;
use crate::values::entry::Value;
use crate::values::error::Error;

pub trait Write {
    fn set(
        &self,
        key: &Key,
        value: Value,
    ) -> Result<(), Error>;

    fn invoke(
        &self,
        id: &str,
    ) -> Result<(), Error>;

    fn choose_engine_host(
        &self,
        id: &str,
    ) -> Result<(), Error>;
}
