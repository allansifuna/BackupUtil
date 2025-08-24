package backuputil

import (
	"fmt"
	"net/smtp"
	"os"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3/s3manager"
	"github.com/enflick/go-email/email"
)

type EmailConfig struct {
	SMTPServer   string
	SMTPPort     string
	SMTPUser     string
	SMTPPassword string
	FromEmail    string
}

func (e *EmailConfig) SendBackupEmail(emailText string, subject string, recipients []string) error {
	emailHeaders := email.NewHeader(e.FromEmail, subject, recipients...)
	message := email.NewMessage(emailHeaders, emailText, emailText)

	auth := smtp.PlainAuth("", e.SMTPUser, e.SMTPPassword, e.SMTPServer)
	err := message.Send(e.SMTPPort, auth)
	if err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}
	return nil
}

type S3Config struct {
	AWSRegion          string
	AWSAccessKeyID     string
	AWSSecretAccessKey string
	S3BucketName       string
}

func (s3 *S3Config) UploadBackup(filename string, path string) (string, error) {

	os.Setenv("AWS_ACCESS_KEY_ID", s3.AWSAccessKeyID)
	os.Setenv("AWS_SECRET_ACCESS_KEY", s3.AWSAccessKeyID)

	// The session the S3 Uploader will use
	sess := session.Must(session.NewSession(&aws.Config{
		Credentials: credentials.NewEnvCredentials(),
		Region:      &s3.AWSRegion,
	}))

	// Create an uploader with the session and default options
	uploader := s3manager.NewUploader(sess)

	f, err := os.Open(filename)
	if err != nil {
		return "", fmt.Errorf("failed to open file %q, %v", filename, err)
	}

	// Upload the file to S3.
	result, err := uploader.Upload(&s3manager.UploadInput{
		Bucket: aws.String(s3.S3BucketName),
		Key:    aws.String(path),
		Body:   f,
	})
	if err != nil {
		return "", fmt.Errorf("failed to upload file, %v", err)
	}
	return aws.StringValue(&result.Location), nil
}

type GPGConfig struct {
	PublicKeyUrl string
}

type StatsDConfig struct {
	StatsDHost string
	StatsDPort string
}

type DatabaseConfig struct {
	Host       string
	Port       string
	Password   string
	Name       string
	RequireSSL string
}

type BackupUtil struct {
	EmailConfig    EmailConfig
	S3Config       S3Config
	GPGConfig      GPGConfig
	StastDConfig   StatsDConfig
	DatabaseConfig DatabaseConfig
}

func New(emalConfig EmailConfig, s3Config S3Config, gpgConfig GPGConfig, statsDConfig StatsDConfig, databaseConfig DatabaseConfig) (*BackupUtil, error) {
	return &BackupUtil{
		EmailConfig:    emalConfig,
		S3Config:       s3Config,
		GPGConfig:      gpgConfig,
		StastDConfig:   statsDConfig,
		DatabaseConfig: databaseConfig,
	}, nil
}

func (b *BackupUtil) DumpDatabase() error {
	return nil
}
