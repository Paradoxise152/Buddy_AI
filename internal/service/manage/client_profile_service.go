package manage

import (
	"context"
	"errors"

	"ASP/internal/api/v1/DTO/request"
	"ASP/internal/api/v1/DTO/response"
	"ASP/internal/repo"
)

type ClientProfileService interface {
	UpdateProfile(ctx context.Context, clientID uint, req request.ClientUpdateProfileRequest) error
	UpdatePassword(ctx context.Context, clientID uint, req request.ClientUpdatePasswordRequest) error
	GetProfile(ctx context.Context, clientID uint) (*response.ClientProfileResponse, error)
}

type clientProfileService struct {
	clientRepo      repo.ClientRepo
	brandRepo       repo.BrandRepo
	deviceModelRepo repo.DeviceModelRepo
	benefitRepo     repo.BenefitRepo
}

func NewClientProfileService(
	clientRepo repo.ClientRepo,
	brandRepo repo.BrandRepo,
	deviceModelRepo repo.DeviceModelRepo,
	benefitRepo repo.BenefitRepo,
) ClientProfileService {
	return &clientProfileService{
		clientRepo:      clientRepo,
		brandRepo:       brandRepo,
		deviceModelRepo: deviceModelRepo,
		benefitRepo:     benefitRepo,
	}
}

func (s *clientProfileService) UpdateProfile(ctx context.Context, clientID uint, req request.ClientUpdateProfileRequest) error {
	// Check if client exists
	_, err := s.clientRepo.GetByID(ctx, clientID)
	if err != nil {
		return err
	}

	// Update Name
	if err := s.clientRepo.UpdateName(ctx, int64(clientID), req.Username); err != nil {
		return err
	}

	// Update Email
	if err := s.clientRepo.UpdateEmail(ctx, int64(clientID), req.Email); err != nil {
		return err
	}

	return nil
}

func (s *clientProfileService) UpdatePassword(ctx context.Context, clientID uint, req request.ClientUpdatePasswordRequest) error {
	// 1. Get Client
	client, err := s.clientRepo.GetByID(ctx, clientID)
	if err != nil {
		return err
	}

	// 2. Verify Old Password
	if !client.CheckPassword(req.OldPassword) {
		return errors.New("old password verification failed")
	}

	// 3. Hash New Password
	if err := client.SetPassword(req.NewPassword); err != nil {
		return err
	}

	// 4. Update Password in Repo
	// Note: SetPassword only updates the struct field, we need to pass the hashed password to the repo
	return s.clientRepo.UpdatePassword(ctx, int64(clientID), client.ClientPassword)
}

func (s *clientProfileService) GetProfile(ctx context.Context, clientID uint) (*response.ClientProfileResponse, error) {
	// 1. Get Client
	client, err := s.clientRepo.GetByID(ctx, clientID)
	if err != nil {
		return nil, err
	}

	// 2. Get Brand Count
	brandCount, err := s.brandRepo.CountByClientID(ctx, clientID)
	if err != nil {
		return nil, err
	}

	// 3. Get Device Type Count
	deviceTypeCount, err := s.deviceModelRepo.CountByClientID(ctx, clientID)
	if err != nil {
		return nil, err
	}

	// 4. Get Device Count
	deviceCount, err := s.brandRepo.CountDevicesByClientID(ctx, clientID)
	if err != nil {
		return nil, err
	}

	return &response.ClientProfileResponse{
		ClientUsername:  client.ClientUsername,
		ClientEmail:     client.ClientEmail,
		BrandCount:      brandCount,
		DeviceTypeCount: deviceTypeCount,
		DeviceCount:     int64(deviceCount),
	}, nil
}
