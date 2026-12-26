use std::rc::Rc;

use crate::values::access::Change;
use crate::values::access::Subscription;

pub type Listener = Rc<dyn Fn(&Change)>;

pub trait Follow {
    fn subscribe(
        &self,
        listener: Listener,
    ) -> Subscription;
}
