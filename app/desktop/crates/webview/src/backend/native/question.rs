use std::sync::{Mutex, PoisonError};

type Reply = Box<dyn Fn(String) + Send>;

pub(crate) struct Question {
    unanswered: Mutex<Option<Reply>>,
}

impl Question {
    pub(crate) fn new(reply: Reply) -> Self {
        Self {
            unanswered: Mutex::new(Some(reply)),
        }
    }

    pub(crate) fn answer(
        &self,
        text: String,
    ) {
        let waiting = self
            .unanswered
            .lock()
            .unwrap_or_else(PoisonError::into_inner)
            .take();
        if let Some(reply) = waiting {
            reply(text);
        }
    }
}

impl Drop for Question {
    fn drop(&mut self) {
        self.answer(String::new());
    }
}

#[cfg(test)]
mod tests {
    use std::sync::mpsc;

    use super::*;

    const CASES: [(&str, &[&str], &str); 3] = [
        ("answered once", &["2"], "2"),
        ("answered twice", &["2", "3"], "2"),
        ("dropped unanswered, as by a page still loading", &[], ""),
    ];

    fn heard(texts: &[&str]) -> Vec<String> {
        let (sink, answers) = mpsc::channel();
        let question = Question::new(Box::new(move |text| sink.send(text).unwrap_or_default()));
        for text in texts {
            question.answer((*text).to_owned());
        }
        drop(question);
        answers.try_iter().collect()
    }

    #[test]
    fn every_question_is_answered_exactly_once() {
        for (name, texts, want) in CASES {
            assert_eq!(heard(texts), [want], "{name}");
        }
    }
}
