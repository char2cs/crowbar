use crate::state::records::{Line, Review, ReviewItem, ReviewPurpose, ReviewSection};

const UNKNOWN_AUTHOR: &str = "unknown author";

impl Review {
    #[must_use]
    pub fn question(&self) -> String {
        match self.purpose {
            ReviewPurpose::TurnOn => format!("Turn on {}?", self.name),
            ReviewPurpose::Update => format!("Update {} to {}?", self.name, self.version),
        }
    }

    #[must_use]
    pub fn go(&self) -> &'static str {
        match self.purpose {
            ReviewPurpose::TurnOn => "Turn on",
            ReviewPurpose::Update => "Update",
        }
    }

    #[must_use]
    pub fn identity(&self) -> Vec<String> {
        let author = Some(self.author.as_str())
            .filter(|author| !author.is_empty())
            .unwrap_or(UNKNOWN_AUTHOR);
        let host = self.host.as_ref().map(|host| format!("On {host}"));
        let description = Some(self.description.clone()).filter(|text| !text.is_empty());
        description
            .into_iter()
            .chain([format!("{} \u{b7} {author}", self.version)])
            .chain(host)
            .collect()
    }

    #[must_use]
    pub fn sections(&self) -> Vec<ReviewSection> {
        let adds = self.adds.iter();
        let adds = adds.map(|add| item(Line::plain(add.kind), &add.names.join(", ")));
        let asks = self.asks.iter();
        let asks = asks.map(|ask| item(Line::plain(&ask.label), &ask.sentence));
        let commands = self.commands.iter();
        let commands = commands.map(|command| item(Line::plain(command).mono(), ""));
        let tools = self.tools.iter();
        let tools = tools.map(|tool| item(Line::plain(&tool.name).mono(), &tool.description));
        let sections = [
            ("Asks for", asks.collect::<Vec<_>>()),
            ("Commands", commands.collect()),
            ("Agent tools", tools.collect()),
            ("Adds", adds.collect()),
        ];
        sections
            .into_iter()
            .filter(|(_, items)| !items.is_empty())
            .map(|(heading, items)| ReviewSection { heading, items })
            .collect()
    }
}

fn item(
    title: Line,
    text: &str,
) -> ReviewItem {
    ReviewItem {
        title,
        text: Some(text.to_owned()).filter(|text| !text.is_empty()),
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::state::records::{ReviewAdd, ReviewAsk, ReviewTool};

    fn run_git() -> ReviewAsk {
        ReviewAsk {
            label: "Run git".to_owned(),
            sentence: "Workflows wants to run git.".to_owned(),
        }
    }

    fn two_tabs() -> ReviewAdd {
        ReviewAdd {
            kind: "Tabs",
            names: vec!["Board".to_owned(), "Task".to_owned()],
        }
    }

    fn undescribed() -> ReviewTool {
        ReviewTool {
            name: "run".to_owned(),
            description: String::new(),
        }
    }

    fn turn_on() -> Review {
        Review {
            purpose: ReviewPurpose::TurnOn,
            name: "Workflows".to_owned(),
            description: String::new(),
            version: "0.9.0".to_owned(),
            author: String::new(),
            host: None,
            adds: vec![two_tabs()],
            asks: vec![run_git()],
            tools: vec![undescribed()],
            commands: Vec::new(),
            reviewed: String::new(),
            refused_answer: None,
        }
    }

    fn update() -> Review {
        Review {
            purpose: ReviewPurpose::Update,
            author: "Ada".to_owned(),
            host: Some("build-box".to_owned()),
            commands: vec!["git clean -fd".to_owned()],
            reviewed: String::new(),
            refused_answer: None,
            ..turn_on()
        }
    }

    #[test]
    fn a_review_asks_to_turn_on_or_to_update_and_says_whose_and_where_it_is() {
        let asked = [turn_on(), update()].map(|review| (review.question(), review.go()));
        assert_eq!(
            asked,
            [
                ("Turn on Workflows?".to_owned(), "Turn on"),
                ("Update Workflows to 0.9.0?".to_owned(), "Update"),
            ]
        );
        assert_eq!(turn_on().identity(), ["0.9.0 · unknown author"]);
        assert_eq!(update().identity(), ["0.9.0 · Ada", "On build-box"]);
        let described = Review {
            description: "Runs checklists.".to_owned(),
            ..turn_on()
        };
        assert_eq!(
            described.identity(),
            ["Runs checklists.", "0.9.0 · unknown author"]
        );
    }

    #[test]
    fn only_the_lists_that_hold_something_are_headed_in_their_order() {
        let headings = |review: Review| -> Vec<&'static str> {
            let sections = review.sections().into_iter();
            sections.map(|section| section.heading).collect()
        };
        assert_eq!(headings(turn_on()), ["Asks for", "Agent tools", "Adds"]);
        assert_eq!(
            headings(update()),
            ["Asks for", "Commands", "Agent tools", "Adds"]
        );
        let sections = turn_on().sections();
        assert_eq!(
            sections[0].items,
            [item(Line::plain("Run git"), "Workflows wants to run git.")]
        );
        assert_eq!(sections[1].items[0].text, None, "nothing is said of it");
        assert_eq!(
            sections[2].items,
            [item(Line::plain("Tabs"), "Board, Task")],
            "one entry says all of a kind"
        );
    }
}
