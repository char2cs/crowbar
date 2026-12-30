use crate::error::Result;
use crate::hosted_page::view::Id;

pub trait PageControl {
    fn eval(
        &self,
        id: Id,
        script: &str,
    ) -> Result<()>;

    fn navigate(
        &self,
        id: Id,
        url: &str,
    ) -> Result<()>;

    fn readdress(
        &self,
        _: Id,
        _: &str,
    ) -> Result<()> {
        Ok(())
    }

    fn zoom(
        &self,
        id: Id,
        factor: f64,
    ) -> Result<()>;
}
