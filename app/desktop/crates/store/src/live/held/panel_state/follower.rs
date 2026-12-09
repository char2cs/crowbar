#[derive(Debug, Clone, Copy, PartialEq, Eq, PartialOrd, Ord, Hash)]
pub struct Follower(u64);

impl Follower {
    pub const MAIN: Self = Self(0);

    pub(super) fn after(self) -> Self {
        Self(self.0 + 1)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn each_next_follower_is_new() {
        let next = Follower::MAIN.after();
        assert!(Follower::MAIN < next && next < next.after());
    }
}
