use gpui::{Bounds, Pixels};

pub trait WebviewHost {
    fn open(
        &self,
        extension: &str,
        entry: &str,
    );

    fn place(
        &self,
        extension: &str,
        bounds: Bounds<Pixels>,
    );

    fn close(
        &self,
        extension: &str,
    );
}
