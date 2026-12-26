use std::path::PathBuf;

pub(crate) struct Picked {
    pub(crate) path: PathBuf,
    pub(crate) name: String,
}

impl Picked {
    pub(crate) fn written(contents: &[u8]) -> std::io::Result<Self> {
        let name = format!("crowbar-body-{}.bin", std::process::id());
        let path = std::env::temp_dir().join(&name);
        std::fs::write(&path, contents)?;
        Ok(Self { path, name })
    }
}

impl Drop for Picked {
    fn drop(&mut self) {
        std::fs::remove_file(&self.path).unwrap();
    }
}
