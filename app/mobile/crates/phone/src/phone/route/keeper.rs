use std::io;

pub trait Keeper {
    fn read(&self) -> io::Result<Option<String>>;

    fn write(
        &self,
        text: &str,
    ) -> io::Result<()>;
}
