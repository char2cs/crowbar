use sheet::Request;

pub trait Voice {
    fn say(
        &self,
        request: &Request,
    );
}
