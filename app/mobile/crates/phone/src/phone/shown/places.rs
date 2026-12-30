use sidebar::{ActiveSpace, HostChoice, HostSpaces};

pub trait Places: HostChoice + HostSpaces + ActiveSpace {}

impl<T: HostChoice + HostSpaces + ActiveSpace> Places for T {}

#[cfg(test)]
mod tests {
    use sidebar::DemoShell;

    use super::*;

    #[test]
    fn what_knows_hosts_and_spaces_knows_the_places() {
        let places: &dyn Places = &DemoShell::rich();
        let host = places.shown_host().unwrap();
        let active = places.active_project().unwrap();
        let listed = places.projects_on(&host);
        assert!(listed.iter().any(|project| project.id == active));
    }
}
