pub trait ReviewWait {
    fn awaits_review(&self) -> bool;
}
