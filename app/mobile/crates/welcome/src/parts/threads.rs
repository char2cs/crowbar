#[derive(Debug, Clone, Copy, PartialEq, Eq, Default)]
pub struct Threads {
    pub all: usize,
    pub working: usize,
    pub waiting: usize,
}

impl Threads {
    pub(crate) fn told(self) -> String {
        let all = match self.all {
            1 => "1 thread".to_owned(),
            many => format!("{many} threads"),
        };
        if self.working > 0 {
            return format!("{all}, {} working", self.working);
        }
        if self.waiting > 0 {
            return format!("{all}, {} waiting for you", self.waiting);
        }
        all
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    type Counts = (usize, usize, usize);

    const CASES: [(Counts, &str); 5] = [
        ((0, 0, 0), "0 threads"),
        ((1, 0, 0), "1 thread"),
        ((12, 2, 1), "12 threads, 2 working"),
        ((3, 0, 1), "3 threads, 1 waiting for you"),
        ((3, 0, 0), "3 threads"),
    ];

    fn threads(
        all: usize,
        working: usize,
        waiting: usize,
    ) -> Threads {
        Threads {
            all,
            working,
            waiting,
        }
    }

    #[test]
    fn what_a_space_is_doing_is_said_in_one_line() {
        for ((all, working, waiting), wanted) in CASES {
            assert_eq!(threads(all, working, waiting).told(), wanted);
        }
    }
}
