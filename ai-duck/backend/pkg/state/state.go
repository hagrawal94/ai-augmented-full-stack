package state

// Ephemeral conversation state for a single request
type ConversationState struct {
	// In the future this might hold recent turn history if we allow multi-turn,
	// but for now it's strictly single-inference scope.
	RequestID string
}

func NewConversationState(requestID string) ConversationState {
	return ConversationState{
		RequestID: requestID,
	}
}
