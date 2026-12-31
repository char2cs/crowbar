use std::path::PathBuf;

use sidebar::{Error, Sink};
use store::{FileDone, Overwrite, SidebarCommands, TemplateOutcome};

pub trait FolderWork: Sink {
    fn list_files(
        &self,
        folder: &str,
        done: FileDone<Vec<String>>,
    ) -> Result<(), Error>;

    fn create_env_template(
        &self,
        template: (&str, &str),
        overwrite: Overwrite,
        done: FileDone<TemplateOutcome>,
    ) -> Result<(), Error>;

    fn upload_files(
        &self,
        folder: &str,
        files: Vec<PathBuf>,
        done: FileDone<Vec<String>>,
    ) -> Result<(), Error>;
}

impl FolderWork for SidebarCommands {
    fn list_files(
        &self,
        folder: &str,
        done: FileDone<Vec<String>>,
    ) -> Result<(), Error> {
        self.list_files(folder, done)
    }

    fn create_env_template(
        &self,
        template: (&str, &str),
        overwrite: Overwrite,
        done: FileDone<TemplateOutcome>,
    ) -> Result<(), Error> {
        self.create_env_template(template, overwrite, done)
    }

    fn upload_files(
        &self,
        folder: &str,
        files: Vec<PathBuf>,
        done: FileDone<Vec<String>>,
    ) -> Result<(), Error> {
        self.upload_files(folder, files, done)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_commands_of_the_store_do_the_work_of_a_folder() {
        fn does_it<T: FolderWork>() -> &'static str {
            std::any::type_name::<T>()
        }
        assert!(does_it::<SidebarCommands>().ends_with("SidebarCommands"));
    }
}
