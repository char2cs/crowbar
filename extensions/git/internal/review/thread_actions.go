package review

func (s *Service) list(values target) (
	reply any,
	err error,
) {
	return s.List(values.Workspace)
}

func (s *Service) post(values postValues) (
	reply any,
	err error,
) {
	return s.Post(values.Workspace, PostInput{
		Comment:    Comment{Author: values.Author, IsAgent: values.IsAgent, Body: values.Body},
		FilePath:   values.FilePath,
		LineNumber: values.LineNumber,
		StartLine:  values.StartLine,
		EndLine:    values.EndLine,
		Side:       values.Side,
	})
}

func (s *Service) reply(values replyValues) (
	reply any,
	err error,
) {
	return s.Reply(values.Workspace, values.Thread, Comment{
		Author:  values.Author,
		IsAgent: values.IsAgent,
		Body:    values.Body,
	})
}

func (s *Service) resolve(values resolveValues) (
	reply any,
	err error,
) {
	if values.Resolved {
		return s.Resolve(values.Workspace, values.Thread)
	}
	return s.Unresolve(values.Workspace, values.Thread)
}

func (s *Service) deleteThread(values threadValues) (
	reply any,
	err error,
) {
	return nil, s.DeleteThread(values.Workspace, values.Thread)
}

func (s *Service) deleteMessage(values messageValues) (
	reply any,
	err error,
) {
	return s.DeleteMessage(values.Workspace, values.Thread, values.Message)
}

func (s *Service) editMessage(values editValues) (
	reply any,
	err error,
) {
	return s.EditMessage(values.Workspace, values.Thread, values.Message, values.Body)
}
