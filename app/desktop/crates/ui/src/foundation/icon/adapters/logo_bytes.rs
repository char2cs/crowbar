use std::io;
use std::path::Path;

pub(crate) fn logo_bytes(path: &Path) -> io::Result<Vec<u8>> {
    std::fs::read(path)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_missing_logo_is_an_error() {
        assert!(logo_bytes(Path::new("/nonexistent/logo.png")).is_err());
    }
}
