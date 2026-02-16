package config

import (
	"fmt"
	"os"
	"sqas/package/log"
)

func NotificationLetter() string {
	path, err := os.Getwd()
	if err != nil {
		log.Errorf("error getting working directory %v:", err)
		return ""
	}

	path = fmt.Sprintf("%s/.storage/reports/notification-letter/", path)
	err = CreateFolderIfDoesntExist(path)
	if err != nil {
		log.Error("error getting notification letter directory: %v", err)
		return ""
	}

	return path
}

func UserProfile() string {
	path, err := os.Getwd()
	if err != nil {
		log.Errorf("error getting working directory %v:", err)
		return ""
	}

	path = fmt.Sprintf("%s/.storage/reports/user-profile/", path)
	err = CreateFolderIfDoesntExist(path)
	if err != nil {
		log.Error("error getting notification letter directory: %v", err)
		return ""
	}

	return path
}

func SchoolAdditionalInformation() string {
	path, err := os.Getwd()

	if err != nil {
		log.Errorf("error getting working directory %v:", err)
		return ""
	}

	path = fmt.Sprintf("%s/.storage/uploads/school-additional-information/", path)
	err = CreateFolderIfDoesntExist(path)
	if err != nil {
		log.Error("error getting school additional information: %v", err)
		return ""
	}
	return path
}

func LearnersDropout() string {
	path, err := os.Getwd()

	if err != nil {
		log.Errorf("error getting working directory %v:", err)
		return ""
	}

	path = fmt.Sprintf("%s/.storage/uploads/learners-dropout/", path)
	err = CreateFolderIfDoesntExist(path)
	if err != nil {
		log.Error("error getting learners dropout: %v", err)
		return ""
	}
	return path
}

func LearnersSpecialNeed() string {
	path, err := os.Getwd()

	if err != nil {
		log.Errorf("error getting working directory %v:", err)
		return ""
	}

	path = fmt.Sprintf("%s/.storage/uploads/learners-special-need/", path)
	err = CreateFolderIfDoesntExist(path)
	if err != nil {
		log.Error("error getting learners with special need: %v", err)
		return ""
	}
	return path
}

func SchoolResponse() string {
	path, err := os.Getwd()

	if err != nil {
		log.Errorf("error getting working directory %v:", err)
		return ""
	}

	path = fmt.Sprintf("%s/.storage/uploads/school-response/", path)
	err = CreateFolderIfDoesntExist(path)
	if err != nil {
		log.Error("error getting school response: %v", err)
		return ""
	}
	return path
}

func WEOVerifyResponse() string {
	path, err := os.Getwd()

	if err != nil {
		log.Errorf("error getting working directory %v:", err)
		return ""
	}

	path = fmt.Sprintf("%s/.storage/uploads/weo-verify-response/", path)
	err = CreateFolderIfDoesntExist(path)
	if err != nil {
		log.Error("error getting school response: %v", err)
		return ""
	}
	return path
}

func WholeSchoolEvaluationReport() string {
	path, err := os.Getwd()
	if err != nil {
		log.Errorf("error getting working directory %v:", err)
		return ""
	}

	path = fmt.Sprintf("%s/.storage/reports/whole-school-evaluation/", path)
	err = CreateFolderIfDoesntExist(path)
	if err != nil {
		log.Errorf("error getting whole school evaluation report  directory: %v", err)
		return ""
	}

	return path
}

func FollowupSchoolEvaluationReport() string {
	path, err := os.Getwd()
	if err != nil {
		log.Errorf("error getting working directory %v:", err)
		return ""
	}

	path = fmt.Sprintf("%s/.storage/reports/followup-school-evaluation/", path)
	err = CreateFolderIfDoesntExist(path)
	if err != nil {
		log.Errorf("error getting followup school evaluation directory: %v", err)
		return ""
	}

	return path
}

func SpecialSchoolEvaluationReport() string {
	path, err := os.Getwd()
	if err != nil {
		log.Errorf("error getting working directory %v:", err)
		return ""
	}

	path = fmt.Sprintf("%s/.storage/reports/special-school-evaluation/", path)
	err = CreateFolderIfDoesntExist(path)
	if err != nil {
		log.Errorf("error getting school evaluation report card directory: %v", err)
		return ""
	}

	return path
}

func SchoolSummaryReportCard() string {
	path, err := os.Getwd()
	if err != nil {
		log.Errorf("error getting working directory %v:", err)
		return ""
	}

	path = fmt.Sprintf("%s/.storage/reports/school-summary-card/", path)
	err = CreateFolderIfDoesntExist(path)
	if err != nil {
		log.Errorf("error getting school summary report card directory: %v", err)
		return ""
	}

	return path
}

// Returns the path of report pdf templates
// Copy all pdf templates from doc/pdf-tempates path to .storage/reports/pdf-templates
func PDFReportTemplates() string {
	path, err := os.Getwd()
	if err != nil {
		log.Errorf("error getting working directory %v:", err)
		return ""
	}

	path = fmt.Sprintf("%s/.storage/reports/pdf-templates/", path)
	err = CreateFolderIfDoesntExist(path)
	if err != nil {
		log.Errorf("error getting pdf templates directory: %v", err)
		return ""
	}

	return path
}

func ExcelReportTemplates() string {
	path, err := os.Getwd()
	if err != nil {
		log.Errorf("error getting working directory %v:", err)
		return ""
	}

	path = fmt.Sprintf("%s/.storage/reports/excel-templates/", path)
	err = CreateFolderIfDoesntExist(path)
	if err != nil {
		log.Errorf("error getting excel templates directory: %v", err)
		return ""
	}

	return path
}

func ConsolidateReportDir() (string, error) {
	path, err := os.Getwd()
	if err != nil {
		log.Error("error getting profile image directory %v", err)
		return "", err
	}
	path = fmt.Sprintf("%s/.storage/reports/consolidated/", path)
	return path, nil
}

func ExcelReportPath() string {
	path, err := os.Getwd()
	if err != nil {
		log.Errorf("error getting working directory %v:", err)
		return ""
	}

	path = fmt.Sprintf("%s/.storage/reports/excel/", path)
	err = CreateFolderIfDoesntExist(path)
	if err != nil {
		log.Error("error getting excel directory: %v", err)
		return ""
	}

	return path
}

func CreateFolderIfDoesntExist(path string) error {
	_, err := os.Stat(path)
	if os.IsNotExist(err) {
		err := os.MkdirAll(path, os.ModePerm)
		if err != nil {
			return err
		}
	}
	return nil
}

func SSVReportDocument() string {
	path, err := os.Getwd()
	if err != nil {
		log.Errorf("error getting working directory %v:", err)
		return ""
	}

	path = fmt.Sprintf("%s/.storage/uploads/ssv-report/", path)
	err = CreateFolderIfDoesntExist(path)
	if err != nil {
		log.Error("error getting school response: %v", err)
		return ""
	}

	return path
}
