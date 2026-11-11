package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
	"github.com/ailuracollective/sports/api/internal/platform/query"
)

type passwordUpdate struct {
	userID    string
	hash      string
	changedAt time.Time
}

type fakeUserRepository struct {
	byEmail   domain.User
	emailErr  error
	byID      domain.User
	idErr     error
	createErr error
	created   []domain.User

	users   []domain.User
	listErr error

	passwordUpdates []passwordUpdate
	updateErr       error
	tokenVersion    int
	tokenVersionErr error
}

func (f *fakeUserRepository) Create(_ context.Context, user domain.User) error {
	f.created = append(f.created, user)
	return f.createErr
}

func (f *fakeUserRepository) ByEmail(_ context.Context, _ string) (domain.User, error) {
	return f.byEmail, f.emailErr
}

func (f *fakeUserRepository) ByID(_ context.Context, _ string) (domain.User, error) {
	return f.byID, f.idErr
}

func (f *fakeUserRepository) List(_ context.Context, _ query.Page, _ []query.Sort, _ []query.Filter) ([]domain.User, int, error) {
	return f.users, len(f.users), f.listErr
}

func (f *fakeUserRepository) UpdatePassword(_ context.Context, userID, hash string, changedAt time.Time) error {
	f.passwordUpdates = append(f.passwordUpdates, passwordUpdate{userID: userID, hash: hash, changedAt: changedAt})
	return f.updateErr
}

func (f *fakeUserRepository) TokenVersion(_ context.Context, _ string) (int, error) {
	return f.tokenVersion, f.tokenVersionErr
}

// passwordCheck records one Verify call so tests can assert which hash an
// attempt was checked against.
type passwordCheck struct {
	hash     string
	password string
}

// fakePasswordHasher uses a reversible "hash:<password>" format, which is enough
// to assert the wiring without bcrypt's cost.
type fakePasswordHasher struct {
	hashErr   error
	verifyErr error
	hashed    []string
	checks    []passwordCheck
}

func (f *fakePasswordHasher) Hash(password string) (string, error) {
	f.hashed = append(f.hashed, password)
	if f.hashErr != nil {
		return "", f.hashErr
	}
	return "hash:" + password, nil
}

func (f *fakePasswordHasher) Verify(hash, password string) error {
	f.checks = append(f.checks, passwordCheck{hash: hash, password: password})
	if f.verifyErr != nil {
		return f.verifyErr
	}
	if hash != "hash:"+password {
		return errors.New("password mismatch")
	}
	return nil
}

type issuedToken struct {
	user      domain.User
	sessionID string
}

type fakeTokenIssuer struct {
	token  Token
	err    error
	issued []issuedToken
}

func (f *fakeTokenIssuer) Issue(user domain.User, sessionID string) (Token, error) {
	f.issued = append(f.issued, issuedToken{user: user, sessionID: sessionID})
	return f.token, f.err
}

type fakeSessionRepository struct {
	session      Session
	started      []string
	rotated      []string
	revoked      []string
	revokedUsers []string
	startErr     error
	rotateErr    error
	revokeErr    error
	revokeAllErr error
}

func (f *fakeSessionRepository) Start(_ context.Context, userID string) (Session, error) {
	f.started = append(f.started, userID)
	return f.session, f.startErr
}

func (f *fakeSessionRepository) Rotate(_ context.Context, refreshToken string) (Session, error) {
	f.rotated = append(f.rotated, refreshToken)
	return f.session, f.rotateErr
}

func (f *fakeSessionRepository) Revoke(_ context.Context, sessionID string) error {
	f.revoked = append(f.revoked, sessionID)
	return f.revokeErr
}

func (f *fakeSessionRepository) RevokeAllForUser(_ context.Context, userID string) error {
	f.revokedUsers = append(f.revokedUsers, userID)
	return f.revokeAllErr
}

type fakePasswordChangeRepository struct {
	changes   []passwordChange
	changeErr error
}

type passwordChange struct {
	userID    string
	hash      string
	changedAt time.Time
}

func (f *fakePasswordChangeRepository) Change(_ context.Context, userID, hash string, changedAt time.Time) error {
	f.changes = append(f.changes, passwordChange{userID: userID, hash: hash, changedAt: changedAt})
	return f.changeErr
}

type createdReset struct {
	userID    string
	token     string
	expiresAt time.Time
}

type fakePasswordResetRepository struct {
	created    []createdReset
	userID     string
	consumeErr error
	createErr  error
	consumed   []string
}

func (f *fakePasswordResetRepository) Create(_ context.Context, userID, token string, expiresAt time.Time) error {
	f.created = append(f.created, createdReset{userID: userID, token: token, expiresAt: expiresAt})
	return f.createErr
}

func (f *fakePasswordResetRepository) Consume(_ context.Context, token string) (string, error) {
	f.consumed = append(f.consumed, token)
	return f.userID, f.consumeErr
}

type sentReset struct {
	to        string
	name      string
	token     string
	expiresAt time.Time
}

type fakeNotifier struct {
	sent []sentReset
	err  error
}

func (f *fakeNotifier) SendPasswordReset(_ context.Context, to, name, token string, expiresAt time.Time) error {
	f.sent = append(f.sent, sentReset{to: to, name: name, token: token, expiresAt: expiresAt})
	return f.err
}

type fakePermissionRepository struct {
	permissions []domain.Permission
	listErr     error

	byID    domain.Permission
	byIDErr error

	created   []domain.Permission
	updated   []domain.Permission
	deleted   []string
	createErr error
	updateErr error
	deleteErr error
}

func (f *fakePermissionRepository) Create(_ context.Context, permission domain.Permission) error {
	f.created = append(f.created, permission)
	return f.createErr
}

func (f *fakePermissionRepository) Update(_ context.Context, permission domain.Permission) error {
	f.updated = append(f.updated, permission)
	return f.updateErr
}

func (f *fakePermissionRepository) Delete(_ context.Context, id string) error {
	f.deleted = append(f.deleted, id)
	return f.deleteErr
}

func (f *fakePermissionRepository) ByID(_ context.Context, _ string) (domain.Permission, error) {
	return f.byID, f.byIDErr
}

func (f *fakePermissionRepository) ByName(_ context.Context, _ string) (domain.Permission, error) {
	return domain.Permission{}, nil
}

func (f *fakePermissionRepository) List(_ context.Context, _ query.Page, _ []query.Sort, _ []query.Filter) ([]domain.Permission, int, error) {
	return f.permissions, len(f.permissions), f.listErr
}

type fakeRoleRepository struct {
	roles   []domain.Role
	listErr error

	byID    domain.Role
	byIDErr error
	byName  domain.Role
	nameErr error

	created   []domain.Role
	updated   []domain.Role
	deleted   []string
	createErr error
	updateErr error
	deleteErr error

	rolePermissions   []domain.Permission
	permissionsErr    error
	setPermissions    []string
	setPermissionsErr error
}

func (f *fakeRoleRepository) Create(_ context.Context, role domain.Role) error {
	f.created = append(f.created, role)
	return f.createErr
}

func (f *fakeRoleRepository) Update(_ context.Context, role domain.Role) error {
	f.updated = append(f.updated, role)
	return f.updateErr
}

func (f *fakeRoleRepository) Delete(_ context.Context, id string) error {
	f.deleted = append(f.deleted, id)
	return f.deleteErr
}

func (f *fakeRoleRepository) ByID(_ context.Context, _ string) (domain.Role, error) {
	return f.byID, f.byIDErr
}

func (f *fakeRoleRepository) ByName(_ context.Context, _ string) (domain.Role, error) {
	return f.byName, f.nameErr
}

func (f *fakeRoleRepository) List(_ context.Context, _ query.Page, _ []query.Sort, _ []query.Filter) ([]domain.Role, int, error) {
	return f.roles, len(f.roles), f.listErr
}

func (f *fakeRoleRepository) Permissions(_ context.Context, _ string, _ query.Page, _ []query.Sort, _ []query.Filter) ([]domain.Permission, int, error) {
	return f.rolePermissions, len(f.rolePermissions), f.permissionsErr
}

func (f *fakeRoleRepository) SetPermissions(_ context.Context, _ string, ids []string) error {
	f.setPermissions = ids
	return f.setPermissionsErr
}

type fakeUserAccessRepository struct {
	roles    []domain.Role
	rolesErr error

	setRoleIDs  []string
	setRolesErr error

	added      []string
	addRoleErr error

	effective    []domain.Permission
	effectiveErr error

	setDirectIDs []string
	setDirectErr error

	hasPermission    bool
	hasPermissionErr error
	checked          []string
}

func (f *fakeUserAccessRepository) Roles(_ context.Context, _ string, _ query.Page, _ []query.Sort, _ []query.Filter) ([]domain.Role, int, error) {
	return f.roles, len(f.roles), f.rolesErr
}

func (f *fakeUserAccessRepository) SetRoles(_ context.Context, _ string, ids []string) error {
	f.setRoleIDs = ids
	return f.setRolesErr
}

func (f *fakeUserAccessRepository) AddRole(_ context.Context, userID, roleID string) error {
	f.added = append(f.added, userID+":"+roleID)
	return f.addRoleErr
}

func (f *fakeUserAccessRepository) EffectivePermissions(_ context.Context, _ string, _ query.Page, _ []query.Sort, _ []query.Filter) ([]domain.Permission, int, error) {
	return f.effective, len(f.effective), f.effectiveErr
}

func (f *fakeUserAccessRepository) SetDirectPermissions(_ context.Context, _ string, ids []string) error {
	f.setDirectIDs = ids
	return f.setDirectErr
}

func (f *fakeUserAccessRepository) HasPermission(_ context.Context, _, permission string) (bool, error) {
	f.checked = append(f.checked, permission)
	return f.hasPermission, f.hasPermissionErr
}
