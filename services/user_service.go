package services

import (
	"context"
	"errors"
	"fmt"
	"log"
	"notarisapp/domain/entities"
	ports "notarisapp/ports/repo"
	"notarisapp/services/helper"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

type UserService struct {
	userPort    *ports.UserPort
	mailService *helper.MailService
	emailJobs   chan helper.EmailJob
	redisClient *redis.Client
}

func NewUserService(userPort *ports.UserPort, mailService *helper.MailService, redisClient *redis.Client) *UserService {
	emailJobs, err := helper.StartEmailWorkerPool(mailService, 3)
	if err != nil {
		log.Printf("Failed to start email worker pool: %v", err)
		emailJobs = make(chan helper.EmailJob) // fallback to a dummy channel
	}
	return &UserService{
		userPort:    userPort,
		mailService: mailService,
		emailJobs:   emailJobs,
		redisClient: redisClient,
	}
}

func (us *UserService) canRequestOTP(email string) (bool, error) {
	ctx := context.Background()
	key := "limit_OTP_" + email

	val, err := us.redisClient.Get(ctx, key).Result()

	if err == redis.Nil {
		return true, nil
	} else if err != nil {
		log.Printf("Redis error for key %s: %v", key, err)
		return true, err
	}

	var lastRequestTime int64
	_, err = fmt.Sscanf(val, "%d", &lastRequestTime)
	if err != nil {
		log.Printf("Error parsing timestamp for key %s: %v", key, err)
		return true, nil
	}

	timeNow := time.Now().Unix()
	timeDiff := timeNow - lastRequestTime

	if timeDiff < 300 {
		return false, nil
	}

	return true, nil
}

func (us *UserService) saveOTPRequest(email string) error {
	ctx := context.Background()
	key := "limit_OTP_" + email

	err := us.redisClient.Set(ctx, key, time.Now().Unix(), 0).Err()
	if err != nil {
		log.Printf("Failed to save OTP request for %s: %v", email, err)
		return err
	}

	us.redisClient.Expire(ctx, key, 5*time.Minute)

	return nil
}

func (us *UserService) Signup(username, email, password string) error {
	existingUser, err := us.userPort.FindUserByEmailOrUsername(email)
	if err == nil && existingUser != nil {
		return errors.New("email already registered")
	}

	existingUser, err = us.userPort.FindUserByEmailOrUsername(username)
	if err == nil && existingUser != nil {

		return errors.New("username already taken")
	}

	allowed, err := us.canRequestOTP(email)
	if err != nil {
		log.Printf("Rate limit check error: %v", err)
	} else if !allowed {
		return errors.New("too many OTP requests. Please wait 5 minutes before requesting again")
	}

	hashedPassword, err := helper.HashPassword(password)
	if err != nil {
		return err
	}

	user := &entities.User{
		Username:   username,
		Email:      email,
		Password:   hashedPassword,
		IsVerified: false,
	}

	err = us.userPort.CreateUser(user)
	if err != nil {
		return err
	}

	otpCode := helper.Generate4DigitCode()

	verify := &entities.VerifyCode{
		UserID: user.ID,
		Code:   otpCode,
		Type:   entities.CodeTypeRegister,
	}

	err = us.userPort.SaveVerifyCode(verify)
	if err != nil {
		return err
	}

	_ = us.saveOTPRequest(email)

	subject := "Email Verification"
	body := `
		<h2>Welcome to NotarisApp!</h2>
		<p>Your verification code is: <strong>` + otpCode + `</strong></p>
		<p>Please use this code to verify your email address.</p>
	`

	us.emailJobs <- helper.EmailJob{
		To:      email,
		Subject: subject,
		Body:    body,
	}

	return nil
}

func (us *UserService) Signin(usernameOrEmail, password string) error {
	user, err := us.userPort.FindUserByEmailOrUsername(usernameOrEmail)
	if err != nil {
		return errors.New("user not found")
	}

	if err := us.userPort.CheckVerify(user.Email); err != nil {
		if strings.Contains(err.Error(), "not verified") {
			return errors.New("account not verified. please verify your email first")
		}
		return errors.New("account verification check failed")
	}

	if !helper.VerifyPassword(user.Password, password) {
		return errors.New("invalid credentials")
	}

	return nil
}
func (us *UserService) ConfirmVerify(email, otpCode string) error {
	user, err := us.userPort.FindUserByEmailOrUsername(email)
	if err != nil {
		return errors.New("user not found")
	}

	vc, err := us.userPort.FindActiveVerifyCode(user.ID, otpCode)
	if err != nil {
		return errors.New("the code is not valid")
	}

	if time.Since(vc.CreatedAt) > 5*time.Minute {
		_ = us.userPort.DeleteAllVerifyCodesByType(vc.UserID, vc.Type)
		return errors.New("the code has been expired")
	}

	err = us.userPort.UpdateUserVerificationStatus(user.ID, true)
	if err != nil {
		return errors.New("failed to verify account")
	}

	_ = us.userPort.DeleteAllVerifyCodesByType(vc.UserID, vc.Type)

	return nil
}
func (us *UserService) ResendOTP(email string) error {
	allowed, err := us.canRequestOTP(email)
	if err != nil {
		log.Printf("Rate limit check error: %v", err)
	} else if !allowed {
		return errors.New("too many OTP requests. Please wait 5 minutes before requesting again")
	}

	user, err := us.userPort.FindUserByEmailOrUsername(email)
	if err != nil {
		return errors.New("user not found")
	}

	if user.IsVerified {
		return errors.New("account already verified")
	}

	err = us.userPort.DeleteAllVerifyCodesByType(user.ID, entities.CodeTypeRegister)
	if err != nil {
		log.Printf("Failed to delete old codes: %v", err)
	}

	otpCode := helper.Generate4DigitCode()

	verify := &entities.VerifyCode{
		UserID: user.ID,
		Code:   otpCode,
		Type:   entities.CodeTypeRegister,
	}

	err = us.userPort.SaveVerifyCode(verify)
	if err != nil {
		return err
	}

	_ = us.saveOTPRequest(email)

	us.emailJobs <- helper.EmailJob{
		To:      email,
		Subject: "New Verification Code",
		Body: `
			<h2>Email Verification</h2>
			<p>Your new verification code is: <strong>` + otpCode + `</strong></p>
			<p>Please use this code to verify your email address.</p>
		`,
	}

	return nil
}

func (us *UserService) softDeleteAllUserVerifyCodes(userID uint, codeType string) error {
	return us.userPort.DeleteAllVerifyCodesByType(userID, codeType)
}
func (us *UserService) ToForgotPassword(email string) error {
	user, err := us.userPort.FindUserByEmailOrUsername(email)
	if err != nil {
		return errors.New("email not registered")
	}

	allowed, _ := us.canRequestOTP(email)
	if !allowed {
		return errors.New("please wait 5 minutes before requesting again")
	}

	_ = us.userPort.DeleteAllVerifyCodesByType(user.ID, entities.CodeTypeForgotPassword)

	code := "F" + helper.Generate4DigitCode()

	verify := &entities.VerifyCode{
		UserID: user.ID,
		Code:   code,
		Type:   entities.CodeTypeForgotPassword,
	}

	err = us.userPort.SaveVerifyCode(verify)
	if err != nil {
		return err
	}

	_ = us.saveOTPRequest(email)

	us.emailJobs <- helper.EmailJob{
		To:      email,
		Subject: "Reset Password",
		Body: `
			<h2>Reset Password</h2>
			<p>Your reset code is: <strong>` + code + `</strong></p>
			<p>This code expires in 5 minutes.</p>
		`,
	}

	return nil
}
func (us *UserService) ResetPassword(email, code, newPassword string) error {
	user, err := us.userPort.FindUserByEmailOrUsername(email)
	if err != nil {
		return errors.New("user not found")
	}

	vc, err := us.userPort.FindForgotPasswordCode(user.ID, code)
	if err != nil {
		return errors.New("invalid code")
	}

	if time.Since(vc.CreatedAt) > 5*time.Minute {
		_ = us.userPort.DeleteAllVerifyCodesByType(vc.UserID, vc.Type)
		return errors.New("code expired")
	}

	hashed, err := helper.HashPassword(newPassword)
	if err != nil {
		return err
	}

	err = us.userPort.UpdatePassword(user.ID, hashed)
	if err != nil {
		return err
	}

	_ = us.userPort.DeleteAllVerifyCodesByType(vc.UserID, vc.Type)

	return nil
}
