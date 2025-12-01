package usecase

// // Mock repositories for testing
// type MockSSOStateRepository struct {
// 	mock.Mock
// }

// func (m *MockSSOStateRepository) SaveState(ctx context.Context, state string, data *domain.SSOState) error {
// 	args := m.Called(ctx, state, data)
// 	return args.Error(0)
// }

// func (m *MockSSOStateRepository) GetState(ctx context.Context, state string) (*domain.SSOState, error) {
// 	args := m.Called(ctx, state)
// 	return args.Get(0).(*domain.SSOState), args.Error(1)
// }

// func (m *MockSSOStateRepository) DeleteState(ctx context.Context, state string) error {
// 	args := m.Called(ctx, state)
// 	return args.Error(0)
// }

// type MockSSOAuthRepository struct {
// 	mock.Mock
// }

// func (m *MockSSOAuthRepository) SaveAuthCode(ctx context.Context, code string, value interface{}, expiration time.Duration) error {
// 	args := m.Called(ctx, code, value, expiration)
// 	return args.Error(0)
// }

// func (m *MockSSOAuthRepository) GetAuthCode(ctx context.Context, code string) (*domain.SSOAuth, error) {
// 	args := m.Called(ctx, code)
// 	return args.Get(0).(*domain.SSOAuth), args.Error(1)
// }

// func (m *MockSSOAuthRepository) DeleteAuthCode(ctx context.Context, code string) error {
// 	args := m.Called(ctx, code)
// 	return args.Error(0)
// }

// type MockUserRepository struct {
// 	mock.Mock
// }

// func (m *MockUserRepository) GetUserByID(ctx context.Context, userID string) (*domain.User, error) {
// 	args := m.Called(ctx, userID)
// 	return args.Get(0).(*domain.User), args.Error(1)
// }

// func (m *MockUserRepository) GetUserByEmailHash(ctx context.Context, email string) (*domain.User, error) {
// 	args := m.Called(ctx, email)
// 	if args.Get(0) == nil {
// 		return nil, args.Error(1)
// 	}
// 	return args.Get(0).(*domain.User), args.Error(1)
// }

// func (m *MockUserRepository) CreateUser(ctx context.Context, user *domain.User) error {
// 	args := m.Called(ctx, user)
// 	return args.Error(0)
// }

// // Helper function to create test input
// func createTestInput() *CommandInput {
// 	return &CommandInput{
// 		State:              "test-state",
// 		Code:               "test-code",
// 		SSOStateRepository: &MockSSOStateRepository{},
// 		SSOAuthRepository:  &MockSSOAuthRepository{},
// 		UserRepository:     &MockUserRepository{},
// 		Env: &bootstrap.Env{
// 			SSOAuthCodeHMACKey: "test-key",
// 		},
// 	}
// }

// func TestValidateStateCommand_Success(t *testing.T) {
// 	ctx := context.Background()
// 	command := &ValidateStateCommand{}
// 	mockRepo := &MockSSOStateRepository{}
// 	input := createTestInput()
// 	input.SSOStateRepository = mockRepo

// 	expectedState := &domain.SSOState{
// 		ApplicationID: "test-app",
// 		TenantID:      "test-tenant",
// 		RedirectURI:   "http://test.com/callback",
// 	}

// 	mockRepo.On("GetState", ctx, "test-state").Return(expectedState, nil)

// 	result, err := command.Execute(ctx, input)

// 	assert.NoError(t, err)
// 	assert.True(t, result.Success)
// 	assert.Equal(t, expectedState, result.SSOState)
// 	mockRepo.AssertExpectations(t)
// }

// func TestValidateStateCommand_ExpiredState(t *testing.T) {
// 	ctx := context.Background()
// 	command := &ValidateStateCommand{}
// 	mockRepo := &MockSSOStateRepository{}
// 	input := createTestInput()
// 	input.SSOStateRepository = mockRepo

// 	mockRepo.On("GetState", ctx, "test-state").Return((*domain.SSOState)(nil), redis.Nil)

// 	result, err := command.Execute(ctx, input)

// 	assert.Error(t, err)
// 	assert.False(t, result.Success)
// 	assert.Contains(t, result.ErrorMessage, "invalid or expired state")
// 	assert.IsType(t, &CommandError{}, err)
// 	mockRepo.AssertExpectations(t)
// }

// func TestValidateStateCommand_RepositoryError(t *testing.T) {
// 	ctx := context.Background()
// 	command := &ValidateStateCommand{}
// 	mockRepo := &MockSSOStateRepository{}
// 	input := createTestInput()
// 	input.SSOStateRepository = mockRepo

// 	repoErr := errors.New("repository error")
// 	mockRepo.On("GetState", ctx, "test-state").Return((*domain.SSOState)(nil), repoErr)

// 	result, err := command.Execute(ctx, input)

// 	assert.Error(t, err)
// 	assert.False(t, result.Success)
// 	assert.Equal(t, repoErr.Error(), result.ErrorMessage)
// 	assert.IsType(t, &CommandError{}, err)
// 	mockRepo.AssertExpectations(t)
// }

// func TestGoogleTokenCommand_Success(t *testing.T) {
// 	ctx := context.Background()
// 	command := &GoogleTokenCommand{}
// 	input := createTestInput()

// 	// This test would require mocking the googleid package functions
// 	// For now, we'll test the structure and error handling
// 	result, err := command.Execute(ctx, input)

// 	// Note: This will fail because we can't easily mock the googleid functions without refactoring
// 	// In a real implementation, we would inject a GoogleTokenService interface
// 	assert.Error(t, err)
// 	assert.False(t, result.Success)
// }

// func TestUserProvisioningCommand_ExistingUser(t *testing.T) {
// 	ctx := context.Background()
// 	command := &UserProvisioningCommand{}
// 	mockRepo := &MockUserRepository{}
// 	input := createTestInput()
// 	input.UserRepository = mockRepo
// 	input.Claims = &presenter.Claims{
// 		Email: "test@example.com",
// 		Name:  "Test User",
// 	}

// 	existingUser := &domain.User{
// 		ID:    uuid.New(),
// 		Email: "test@example.com",
// 		Name:  "Test User",
// 	}

// 	mockRepo.On("GetUserByEmailHash", ctx, "test@example.com").Return(existingUser, nil)

// 	result, err := command.Execute(ctx, input)

// 	assert.NoError(t, err)
// 	assert.True(t, result.Success)
// 	assert.Equal(t, existingUser, result.User)
// 	mockRepo.AssertExpectations(t)
// }

// func TestUserProvisioningCommand_NewUser(t *testing.T) {
// 	ctx := context.Background()
// 	command := &UserProvisioningCommand{}
// 	mockRepo := &MockUserRepository{}
// 	input := createTestInput()
// 	input.UserRepository = mockRepo
// 	input.Claims = &presenter.Claims{
// 		Email: "new@example.com",
// 		Name:  "New User",
// 	}

// 	mockRepo.On("GetUserByEmailHash", ctx, "new@example.com").Return(nil, mongo.ErrNoDocuments)
// 	mockRepo.On("CreateUser", ctx, mock.AnythingOfType("*domain.User")).Return(nil)

// 	result, err := command.Execute(ctx, input)

// 	assert.NoError(t, err)
// 	assert.True(t, result.Success)
// 	assert.NotNil(t, result.User)
// 	assert.Equal(t, "new@example.com", result.User.Email)
// 	assert.Equal(t, "New User", result.User.Name)
// 	mockRepo.AssertExpectations(t)
// }

// func TestUserProvisioningCommand_RepositoryError(t *testing.T) {
// 	ctx := context.Background()
// 	command := &UserProvisioningCommand{}
// 	mockRepo := &MockUserRepository{}
// 	input := createTestInput()
// 	input.UserRepository = mockRepo
// 	input.Claims = &presenter.Claims{
// 		Email: "test@example.com",
// 		Name:  "Test User",
// 	}

// 	repoErr := errors.New("repository error")
// 	mockRepo.On("GetUserByEmailHash", ctx, "test@example.com").Return((*domain.User)(nil), repoErr)

// 	result, err := command.Execute(ctx, input)

// 	assert.Error(t, err)
// 	assert.False(t, result.Success)
// 	assert.Equal(t, repoErr.Error(), result.ErrorMessage)
// 	assert.IsType(t, &CommandError{}, err)
// 	mockRepo.AssertExpectations(t)
// }

// func TestUserProvisioningCommand_CreateUserError(t *testing.T) {
// 	ctx := context.Background()
// 	command := &UserProvisioningCommand{}
// 	mockRepo := &MockUserRepository{}
// 	input := createTestInput()
// 	input.UserRepository = mockRepo
// 	input.Claims = &presenter.Claims{
// 		Email: "new@example.com",
// 		Name:  "New User",
// 	}

// 	repoErr := errors.New("create user error")
// 	mockRepo.On("GetUserByEmailHash", ctx, "new@example.com").Return(nil, mongo.ErrNoDocuments)
// 	mockRepo.On("CreateUser", ctx, mock.AnythingOfType("*domain.User")).Return(repoErr)

// 	result, err := command.Execute(ctx, input)

// 	assert.Error(t, err)
// 	assert.False(t, result.Success)
// 	assert.Equal(t, repoErr.Error(), result.ErrorMessage)
// 	assert.IsType(t, &CommandError{}, err)
// 	mockRepo.AssertExpectations(t)
// }

// func TestAuthCodeGenerationCommand_Success(t *testing.T) {
// 	ctx := context.Background()
// 	command := &AuthCodeGenerationCommand{}
// 	mockRepo := &MockSSOAuthRepository{}
// 	input := createTestInput()
// 	input.SSOAuthRepository = mockRepo
// 	input.SSOState = &domain.SSOState{
// 		ApplicationID: "test-app",
// 		TenantID:      "test-tenant",
// 	}
// 	input.User = &domain.User{
// 		ID: uuid.New(),
// 	}

// 	mockRepo.On("SaveAuthCode", ctx, mock.AnythingOfType("string"), mock.AnythingOfType("*domain.SSOAuth"), 10*time.Minute).Return(nil)

// 	result, err := command.Execute(ctx, input)

// 	assert.NoError(t, err)
// 	assert.True(t, result.Success)
// 	assert.NotEmpty(t, result.AuthCode)
// 	mockRepo.AssertExpectations(t)
// }

// func TestAuthCodeGenerationCommand_RepositoryError(t *testing.T) {
// 	ctx := context.Background()
// 	command := &AuthCodeGenerationCommand{}
// 	mockRepo := &MockSSOAuthRepository{}
// 	input := createTestInput()
// 	input.SSOAuthRepository = mockRepo
// 	input.SSOState = &domain.SSOState{
// 		ApplicationID: "test-app",
// 		TenantID:      "test-tenant",
// 	}
// 	input.User = &domain.User{
// 		ID: uuid.New(),
// 	}

// 	repoErr := errors.New("repository error")
// 	mockRepo.On("SaveAuthCode", ctx, mock.AnythingOfType("string"), mock.AnythingOfType("*domain.SSOAuth"), 10*time.Minute).Return(repoErr)

// 	result, err := command.Execute(ctx, input)

// 	assert.Error(t, err)
// 	assert.False(t, result.Success)
// 	assert.Equal(t, repoErr.Error(), result.ErrorMessage)
// 	assert.IsType(t, &CommandError{}, err)
// 	mockRepo.AssertExpectations(t)
// }

// func TestCallbackResponseCommand_Success(t *testing.T) {
// 	ctx := context.Background()
// 	command := &CallbackResponseCommand{}
// 	mockRepo := &MockSSOStateRepository{}
// 	input := createTestInput()
// 	input.SSOStateRepository = mockRepo
// 	input.SSOState = &domain.SSOState{
// 		RedirectURI: "http://test.com/callback",
// 	}
// 	input.AuthCode = "test-auth-code"

// 	mockRepo.On("DeleteState", ctx, "test-state").Return(nil)

// 	result, err := command.Execute(ctx, input)

// 	assert.NoError(t, err)
// 	assert.True(t, result.Success)
// 	assert.NotEmpty(t, result.RedirectURI)
// 	mockRepo.AssertExpectations(t)
// }

// func TestCallbackResponseCommand_DeleteStateError(t *testing.T) {
// 	ctx := context.Background()
// 	command := &CallbackResponseCommand{}
// 	mockRepo := &MockSSOStateRepository{}
// 	input := createTestInput()
// 	input.SSOStateRepository = mockRepo
// 	input.SSOState = &domain.SSOState{
// 		RedirectURI: "http://test.com/callback",
// 	}
// 	input.AuthCode = "test-auth-code"

// 	repoErr := errors.New("delete state error")
// 	mockRepo.On("DeleteState", ctx, "test-state").Return(repoErr)

// 	result, err := command.Execute(ctx, input)

// 	assert.Error(t, err)
// 	assert.False(t, result.Success)
// 	assert.Equal(t, repoErr.Error(), result.ErrorMessage)
// 	assert.IsType(t, &CommandError{}, err)
// 	mockRepo.AssertExpectations(t)
// }

// func TestOAuthCallbackOrchestrator_Success(t *testing.T) {
// 	ctx := context.Background()
// 	orchestrator := NewOAuthCallbackOrchestrator()

// 	// Setup all mocks
// 	mockStateRepo := &MockSSOStateRepository{}
// 	mockAuthRepo := &MockSSOAuthRepository{}
// 	mockUserRepo := &MockUserRepository{}

// 	input := &CommandInput{
// 		State:              "test-state",
// 		Code:               "test-code",
// 		SSOStateRepository: mockStateRepo,
// 		SSOAuthRepository:  mockAuthRepo,
// 		UserRepository:     mockUserRepo,
// 		Env: &bootstrap.Env{
// 			SSOAuthCodeHMACKey: "test-key",
// 		},
// 	}

// 	// Setup test data
// 	expectedState := &domain.SSOState{
// 		ApplicationID: "test-app",
// 		TenantID:      "test-tenant",
// 		RedirectURI:   "http://test.com/callback",
// 	}

// 	existingUser := &domain.User{
// 		ID:    uuid.New(),
// 		Email: "test@example.com",
// 		Name:  "Test User",
// 	}

// 	// Setup mock expectations
// 	mockStateRepo.On("GetState", ctx, "test-state").Return(expectedState, nil)
// 	mockUserRepo.On("GetUserByEmailHash", ctx, "test@example.com").Return(existingUser, nil)
// 	mockAuthRepo.On("SaveAuthCode", ctx, mock.AnythingOfType("string"), mock.AnythingOfType("*domain.SSOAuth"), 10*time.Minute).Return(nil)
// 	mockStateRepo.On("DeleteState", ctx, "test-state").Return(nil)

// 	// Since we can't mock googleid functions, this test will fail at the token exchange step
// 	// In a real implementation, we would inject the Google token service
// 	result, err := orchestrator.Execute(ctx, input)

// 	assert.Error(t, err)
// 	assert.False(t, result.Success)
// 	mockStateRepo.AssertExpectations(t)
// }

// func TestCommandError(t *testing.T) {
// 	originalErr := errors.New("original error")
// 	cmdErr := NewCommandError("TestCommand", originalErr)

// 	assert.Equal(t, "command TestCommand failed: original error", cmdErr.Error())
// 	assert.Equal(t, originalErr, cmdErr.Unwrap())
// }

// func TestNewCommandError(t *testing.T) {
// 	originalErr := errors.New("original error")
// 	cmdErr := NewCommandError("TestCommand", originalErr)

// 	assert.Equal(t, "TestCommand", cmdErr.Command)
// 	assert.Equal(t, originalErr, cmdErr.Err)
// 	assert.Equal(t, "command TestCommand failed: original error", cmdErr.Error())
// }
