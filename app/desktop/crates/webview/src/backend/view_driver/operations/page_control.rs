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

#[cfg(test)]
mod tests {
    use super::*;

    struct NeverLoadsAgain;

    impl PageControl for NeverLoadsAgain {
        fn eval(
            &self,
            _: Id,
            _: &str,
        ) -> Result<()> {
            Ok(())
        }

        fn navigate(
            &self,
            _: Id,
            _: &str,
        ) -> Result<()> {
            Ok(())
        }

        fn zoom(
            &self,
            _: Id,
            _: f64,
        ) -> Result<()> {
            Ok(())
        }
    }

    #[test]
    fn a_backend_that_loads_no_page_by_itself_needs_no_address() {
        let answer = NeverLoadsAgain.readdress(Id(1), "crowbar://local/?g=2");
        assert!(answer.is_ok());
    }
}
