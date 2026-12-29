#[cfg(test)]
mod tests {
    use browseragent::AgentOp;
    use gpui::TestAppContext;
    use layout::Command;
    use protocol::PaneId;
    use webview::{Call, PageEvent};

    use super::super::test_support::agent::{Agent, SECOND, WORK, again, hears, opens};
    use super::super::test_support::spot::spot;
    use super::super::test_support::users::{USERS, User, beside_an_editor};
    use super::super::test_support::{
        Summon, page_holds_keys, press_address_bar, press_into_the_page, summon, with_a_page_typing,
    };
    use crate::shell::shell_view::ShellView;
    use crate::shell::shell_view::test_support::Opened;

    fn keys_handed(
        opened: &Opened,
        from: usize,
    ) -> Vec<Call> {
        let handed = |call: &Call| matches!(call, Call::Focus { .. } | Call::FocusParent { .. });
        let calls = opened.mock.calls().into_iter().skip(from);
        calls.filter(handed).collect()
    }

    fn works_beside(
        cx: &mut TestAppContext,
        (name, arrange): User,
    ) {
        let mut opened = with_a_page_typing(cx);
        arrange(&mut opened);
        let mut agent = Agent::attach(&mut opened);
        let before = spot(&mut opened, agent.tab.as_ref());
        let from = opened.mock.calls().len();
        for (step, act) in WORK {
            act(&mut agent, &mut opened);
            assert_eq!(
                spot(&mut opened, agent.tab.as_ref()),
                before,
                "{name}: {step}"
            );
            assert_eq!(keys_handed(&opened, from), [], "{name}: {step}");
        }
    }

    #[gpui::test]
    fn whatever_an_agent_does_with_its_tab_the_user_stays_where_they_were(cx: &mut TestAppContext) {
        for user in USERS {
            works_beside(cx, user);
        }
    }

    fn browser_tabs(opened: &Opened) -> Vec<PaneId> {
        let read = |shell: &ShellView, _: &gpui::App| {
            let tabs = shell.state.browser_tabs().into_iter();
            tabs.map(|tab| PaneId::new(&tab.id).unwrap()).collect()
        };
        opened.shell.read_with(&opened.window, read)
    }

    fn selects(
        opened: &mut Opened,
        agent: &Agent,
    ) {
        let pane = agent.tab.clone().expect("the agent's tab");
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.apply_guarded(vec![Command::FocusPane { pane }], cx);
        });
        opened.window.run_until_parked();
    }

    fn types_in_the_page(
        opened: &mut Opened,
        agent: &Agent,
    ) {
        selects(opened, agent);
        hears(opened, [PageEvent::Pressed]);
    }

    fn types_in_its_address_bar(
        opened: &mut Opened,
        agent: &Agent,
    ) {
        selects(opened, agent);
        press_address_bar(opened, agent.tab.as_ref().expect("the agent's tab"));
    }

    fn sent_to(
        opened: &Opened,
        from: usize,
    ) -> Vec<String> {
        let calls = opened.mock.calls().into_iter().skip(from);
        let urls = calls.filter_map(|call| match call {
            Call::Navigate { url, .. } => Some(url),
            _ => None,
        });
        urls.collect()
    }

    #[gpui::test]
    fn an_agent_asking_for_another_address_leaves_the_page_the_user_types_in(
        cx: &mut TestAppContext
    ) {
        let mut opened = with_a_page_typing(cx);
        let mut agent = Agent::attach(&mut opened);
        opens(&mut agent, &mut opened);
        types_in_the_page(&mut opened, &agent);
        let theirs = agent.tab.take();
        let (before, tabs) = (spot(&mut opened, agent.tab.as_ref()), browser_tabs(&opened));
        assert_eq!(theirs.as_slice(), tabs, "the only tab");
        let from = opened.mock.calls().len();
        agent.ask(&mut opened, again(None));
        assert_eq!(browser_tabs(&opened), tabs, "it may look at that page");
        agent.ask(&mut opened, again(Some(SECOND)));
        assert_eq!(browser_tabs(&opened).len(), 2, "it got a tab of its own");
        assert_eq!(spot(&mut opened, agent.tab.as_ref()), before);
        assert_eq!(keys_handed(&opened, from), []);
        assert_eq!(sent_to(&opened, from), [SECOND]);
    }

    fn works_in_the_tab_shown(
        cx: &mut TestAppContext,
        (name, arrange): (&str, fn(&mut Opened, &Agent)),
    ) {
        let mut opened = with_a_page_typing(cx);
        let mut agent = Agent::attach(&mut opened);
        opens(&mut agent, &mut opened);
        selects(&mut opened, &agent);
        arrange(&mut opened, &agent);
        let before = spot(&mut opened, None);
        let from = opened.mock.calls().len();
        for (step, act) in WORK.into_iter().skip(1).take(WORK.len() - 2) {
            act(&mut agent, &mut opened);
            assert_eq!(spot(&mut opened, None), before, "{name}: {step}");
            assert_eq!(keys_handed(&opened, from), [], "{name}: {step}");
        }
    }

    #[gpui::test]
    fn an_agent_at_work_in_the_tab_the_user_looks_at_takes_nothing_from_them(
        cx: &mut TestAppContext
    ) {
        let users: [(&str, fn(&mut Opened, &Agent)); 3] = [
            ("typing in the chat beside it", |opened, _| {
                press_into_the_page(opened);
            }),
            ("typing in the page", |opened, _| {
                hears(opened, [PageEvent::Pressed]);
            }),
            ("typing in its address bar", types_in_its_address_bar),
        ];
        for user in users {
            works_in_the_tab_shown(cx, user);
        }
    }

    #[gpui::test]
    fn an_agent_closing_the_tab_shown_beside_a_chat_leaves_the_keyboard_in_the_chat(
        cx: &mut TestAppContext
    ) {
        let mut opened = with_a_page_typing(cx);
        beside_an_editor(&mut opened);
        let mut agent = Agent::attach(&mut opened);
        let before = spot(&mut opened, agent.tab.as_ref());
        opens(&mut agent, &mut opened);
        selects(&mut opened, &agent);
        press_into_the_page(&mut opened);
        let from = opened.mock.calls().len();
        agent.ask(&mut opened, AgentOp::Close);
        assert_eq!(
            spot(&mut opened, agent.tab.as_ref()),
            before,
            "the editor tab is back"
        );
        assert_eq!(keys_handed(&opened, from), []);
    }

    #[gpui::test]
    fn closing_the_tab_the_user_types_in_hands_the_keyboard_to_the_chat_beside_it(
        cx: &mut TestAppContext
    ) {
        let types: [fn(&mut Opened, &Agent); 2] = [types_in_the_page, types_in_its_address_bar];
        for type_there in types {
            let mut opened = with_a_page_typing(cx);
            let mut agent = Agent::attach(&mut opened);
            opens(&mut agent, &mut opened);
            type_there(&mut opened, &agent);
            agent.ask(&mut opened, AgentOp::Close);
            assert_eq!(browser_tabs(&opened), []);
            assert!(page_holds_keys(&mut opened), "the chat is all that is left");
            summon(&mut opened, Summon::SearchKey);
            let before = spot(&mut opened, None);
            opens(&mut agent, &mut opened);
            assert_eq!(spot(&mut opened, agent.tab.as_ref()), before, "once only");
        }
    }
}
