package database

import (
	"fmt"
	"log/slog"
	"os"

	"recrutamento-backend/internal/models"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var seedLogger = slog.New(slog.NewJSONHandler(os.Stdout, nil))

type seedUser struct {
	email           string
	password        string
	role            string
	fullName        string
	phone           string
	location        string
	headline        string
	summary         string
	skills          string
	experienceYears int
	education       string
	portfolioURL    string
	linkedinURL     string
	avatarURL       string
}

var defaultRecruiter = seedUser{email: "recruiter@demo.com", password: "demo123456", role: "recruiter", fullName: "Recrutador Demo"}
var defaultRecruiterTwo = seedUser{email: "recruiter2@demo.com", password: "demo123456", role: "recruiter", fullName: "Recrutador Dois"}
var defaultCandidate = seedUser{
	email:           "candidate@demo.com",
	password:        "demo123456",
	role:            "candidate",
	fullName:        "Candidato Demo",
	phone:           "+55 11 98888-1000",
	location:        "Sao Paulo, SP",
	headline:        "Desenvolvedor Full Stack",
	summary:         "Profissional com foco em React, Go e arquitetura de APIs escalaveis.",
	skills:          "Go, React, TypeScript, PostgreSQL, Docker, GitHub Actions",
	experienceYears: 4,
	education:       "Bacharelado em Ciencia da Computacao - USP",
	portfolioURL:    "https://portfolio-demo.dev",
	linkedinURL:     "https://www.linkedin.com/in/candidato-demo",
	avatarURL:       "https://i.pravatar.cc/300?img=11",
}

var additionalCandidates = []seedUser{
	{
		email:           "ana.souza@demo.com",
		password:        "demo123456",
		role:            "candidate",
		fullName:        "Ana Souza",
		phone:           "+55 11 98888-1001",
		location:        "Sao Paulo, SP",
		headline:        "Frontend Engineer React",
		summary:         "Engenheira de software com experiencia em interfaces acessiveis e de alta performance.",
		skills:          "React, TypeScript, Vite, Cypress, Tailwind CSS, Figma",
		experienceYears: 3,
		education:       "Tecnologo em Analise e Desenvolvimento de Sistemas - FIAP",
		portfolioURL:    "https://anasouza.dev",
		linkedinURL:     "https://www.linkedin.com/in/anasouza-dev",
		avatarURL:       "https://i.pravatar.cc/300?img=12",
	},
	{
		email:           "bruno.lima@demo.com",
		password:        "demo123456",
		role:            "candidate",
		fullName:        "Bruno Lima",
		phone:           "+55 21 97777-2002",
		location:        "Rio de Janeiro, RJ",
		headline:        "Backend Engineer Go",
		summary:         "Especialista em APIs REST, mensageria e modelagem de dados em ambientes distribuidos.",
		skills:          "Go, PostgreSQL, Redis, RabbitMQ, Docker, Kubernetes",
		experienceYears: 5,
		education:       "Bacharelado em Sistemas de Informacao - UFRJ",
		portfolioURL:    "https://brunolima.dev",
		linkedinURL:     "https://www.linkedin.com/in/bruno-lima-go",
		avatarURL:       "https://i.pravatar.cc/300?img=13",
	},
	{
		email:           "carla.mendes@demo.com",
		password:        "demo123456",
		role:            "candidate",
		fullName:        "Carla Mendes",
		phone:           "+55 31 96666-3003",
		location:        "Belo Horizonte, MG",
		headline:        "Fullstack Developer",
		summary:         "Atua no ciclo completo de produto com foco em entrega continua e qualidade de codigo.",
		skills:          "Node.js, React, TypeScript, PostgreSQL, Jest, Docker",
		experienceYears: 4,
		education:       "Engenharia de Software - PUC Minas",
		portfolioURL:    "https://carlamendes.dev",
		linkedinURL:     "https://www.linkedin.com/in/carla-mendes-tech",
		avatarURL:       "https://i.pravatar.cc/300?img=14",
	},
	{
		email:           "diego.oliveira@demo.com",
		password:        "demo123456",
		role:            "candidate",
		fullName:        "Diego Oliveira",
		phone:           "+55 41 95555-4004",
		location:        "Curitiba, PR",
		headline:        "DevOps / SRE",
		summary:         "Profissional de infraestrutura focado em observabilidade, confiabilidade e automacao.",
		skills:          "AWS, Terraform, Kubernetes, Prometheus, Grafana, GitHub Actions",
		experienceYears: 6,
		education:       "Bacharelado em Engenharia da Computacao - UTFPR",
		portfolioURL:    "https://diegooliveira.dev",
		linkedinURL:     "https://www.linkedin.com/in/diego-oliveira-sre",
		avatarURL:       "https://i.pravatar.cc/300?img=15",
	},
	{
		email:           "elisa.rocha@demo.com",
		password:        "demo123456",
		role:            "candidate",
		fullName:        "Elisa Rocha",
		phone:           "+55 51 94444-5005",
		location:        "Porto Alegre, RS",
		headline:        "QA Automation Engineer",
		summary:         "Especialista em automacao de testes, qualidade de software e cobertura end-to-end.",
		skills:          "Cypress, Playwright, Jest, TypeScript, CI/CD, Test Strategy",
		experienceYears: 5,
		education:       "Sistemas para Internet - IFRS",
		portfolioURL:    "https://elisarocha.dev",
		linkedinURL:     "https://www.linkedin.com/in/elisa-rocha-qa",
		avatarURL:       "https://i.pravatar.cc/300?img=16",
	},
	{
		email:           "felipe.costa@demo.com",
		password:        "demo123456",
		role:            "candidate",
		fullName:        "Felipe Costa",
		phone:           "+55 11 93333-6006",
		location:        "Campinas, SP",
		headline:        "Data Engineer",
		summary:         "Construcao de pipelines de dados e plataformas analiticas para tomada de decisao.",
		skills:          "Python, SQL, Airflow, dbt, BigQuery, AWS Glue",
		experienceYears: 4,
		education:       "Ciencia de Dados - Unicamp",
		portfolioURL:    "https://felipecosta.dev",
		linkedinURL:     "https://www.linkedin.com/in/felipe-costa-data",
		avatarURL:       "https://i.pravatar.cc/300?img=17",
	},
	{
		email:           "gabriela.almeida@demo.com",
		password:        "demo123456",
		role:            "candidate",
		fullName:        "Gabriela Almeida",
		phone:           "+55 85 92222-7007",
		location:        "Fortaleza, CE",
		headline:        "Product Engineer",
		summary:         "Integra tecnologia e negocio para construir produtos digitais orientados a impacto.",
		skills:          "React, Node.js, Product Discovery, A/B Testing, Analytics",
		experienceYears: 3,
		education:       "Engenharia de Computacao - UFC",
		portfolioURL:    "https://gabrielalmeida.dev",
		linkedinURL:     "https://www.linkedin.com/in/gabriela-almeida-product",
		avatarURL:       "https://i.pravatar.cc/300?img=18",
	},
	{
		email:           "henrique.nunes@demo.com",
		password:        "demo123456",
		role:            "candidate",
		fullName:        "Henrique Nunes",
		phone:           "+55 27 91111-8008",
		location:        "Vitoria, ES",
		headline:        "Mobile Engineer Flutter",
		summary:         "Desenvolvedor mobile com experiencia em apps multiplataforma e arquitetura limpa.",
		skills:          "Flutter, Dart, Firebase, REST API, Clean Architecture",
		experienceYears: 4,
		education:       "Sistemas de Informacao - UFES",
		portfolioURL:    "https://henriquenunes.dev",
		linkedinURL:     "https://www.linkedin.com/in/henrique-nunes-mobile",
		avatarURL:       "https://i.pravatar.cc/300?img=19",
	},
	{
		email:           "isabela.freitas@demo.com",
		password:        "demo123456",
		role:            "candidate",
		fullName:        "Isabela Freitas",
		phone:           "+55 71 90000-9009",
		location:        "Salvador, BA",
		headline:        "Cloud Security Engineer",
		summary:         "Especialista em seguranca de cloud com foco em postura, compliance e resposta a incidentes.",
		skills:          "AWS Security, IAM, Terraform, SIEM, DevSecOps",
		experienceYears: 6,
		education:       "Redes de Computadores - IFBA",
		portfolioURL:    "https://isabelafreitas.dev",
		linkedinURL:     "https://www.linkedin.com/in/isabela-freitas-security",
		avatarURL:       "https://i.pravatar.cc/300?img=20",
	},
	{
		email:           "joao.pereira@demo.com",
		password:        "demo123456",
		role:            "candidate",
		fullName:        "Joao Pereira",
		phone:           "+55 62 98888-1010",
		location:        "Goiania, GO",
		headline:        "Backend Java/Go Developer",
		summary:         "Experiencia com sistemas transacionais e integracoes em larga escala.",
		skills:          "Java, Go, Spring Boot, PostgreSQL, Kafka, Docker",
		experienceYears: 5,
		education:       "Ciencia da Computacao - UFG",
		portfolioURL:    "https://joaopereira.dev",
		linkedinURL:     "https://www.linkedin.com/in/joao-pereira-backend",
		avatarURL:       "https://i.pravatar.cc/300?img=21",
	},
}

var vacancy35CandidateEmails = []string{
	"candidate@demo.com",
	"ana.souza@demo.com",
	"bruno.lima@demo.com",
	"carla.mendes@demo.com",
	"diego.oliveira@demo.com",
}

var recruiterTwoCandidateEmails = []string{
	"candidate@demo.com",
	"ana.souza@demo.com",
	"bruno.lima@demo.com",
	"carla.mendes@demo.com",
	"diego.oliveira@demo.com",
	"elisa.rocha@demo.com",
}

var recruiterTwoExactVacancyCandidateEmails = []string{
	"candidate@demo.com",
	"ana.souza@demo.com",
	"bruno.lima@demo.com",
	"carla.mendes@demo.com",
	"diego.oliveira@demo.com",
}

func Seed(db *gorm.DB) {
	seedLogger.Info("seed: iniciando carga de dados de exemplo")

	recruiter := ensureUser(db, defaultRecruiter)
	recruiterTwo := ensureUser(db, defaultRecruiterTwo)
	candidate := ensureUser(db, defaultCandidate)
	createdCandidates := make([]models.User, 0, len(additionalCandidates)+1)
	createdCandidates = append(createdCandidates, candidate)
	for _, candidateSeed := range additionalCandidates {
		createdCandidates = append(createdCandidates, ensureUser(db, candidateSeed))
	}

	vacancies := []models.Vacancy{
		{
			Title:       "Engenheiro(a) de Software Backend",
			Description: "Desenvolvedor(a) Go/Python para construcao de APIs REST e microsservicos.\n\nTecnologias: Go, Python, PostgreSQL, Redis, Docker, Kubernetes\nExperiencia minima: 3-5 anos\nSalario: R$ 10.000 - R$ 16.000/mes\n\nResponsabilidades:\n- Arquitetar e desenvolver microsservicos escalaveis\n- Otimizar performance de APIs\n- Implementar CI/CD com GitHub Actions\n- Colaborar com times cross-funcionais\n\nBeneficios:\n- Vale refeicao e transporte\n- Plano de saude completo\n- Desenvolvimento continuo",
			Location:    "Sao Paulo, SP",
			WorkModel:   "hibrido",
			CreatedByID: recruiter.ID,
		},
		{
			Title:       "Desenvolvedor(a) Frontend React",
			Description: "Profissional apaixonado(a) por interfaces reativas e acessibilidade.\n\nTecnologias: React, TypeScript, Vite, Tailwind CSS, Jest, Cypress\nExperiencia minima: 2-4 anos\nSalario: R$ 8.000 - R$ 14.000/mes\n\nO que buscamos:\n- Experiencia solida em React e TypeScript\n- Boas praticas em testes E2E\n- Atencao com acessibilidade (WCAG)\n- Versionamento com Git\n\nDiferenciais:\n- GraphQL\n- Testes de performancia\n- Design System",
			Location:    "Rio de Janeiro, RJ",
			WorkModel:   "remoto",
			CreatedByID: recruiter.ID,
		},
		{
			Title:       "Tech Lead Fullstack",
			Description: "Lideranca tecnica de time de produto de alto desempenho.\n\nTecnologias: Go, React, TypeScript, PostgreSQL, Docker, AWS\nExperiencia minima: 5+ anos\nSalario: R$ 18.000 - R$ 28.000/mes\n\nAtribuicoes:\n- Arquitetura de sistemas escalaveis\n- Mentoria e desenvolvimento de engenheiros\n- Code reviews e padroes de qualidade\n- Planejamento tecnico com product\n- Decisoes sobre stack e infraestrutura\n\nDiferenciais:\n- Experiencia em startups\n- Conhecimento de metodologias agiles",
			Location:    "Belo Horizonte, MG",
			WorkModel:   "presencial",
			CreatedByID: recruiter.ID,
		},
		{
			Title:       "Analista DevOps / SRE",
			Description: "Especialista em infraestrutura, observabilidade e confiabilidade.\n\nTecnologias: Docker, Kubernetes, GitHub Actions, Terraform, Prometheus, Grafana\nExperiencia minima: 3-4 anos\nSalario: R$ 12.000 - R$ 18.000/mes\n\nResponsabilidades:\n- Gerenciar infraestrutura em cloud (AWS/GCP/Azure)\n- Implementar CI/CD e automacao\n- Monitoramento e alertas\n- Disaster recovery e backup\n- Otimizacao de custos\n\nPreferencial:\n- Experiencia com Kubernetes\n- Scripting em Python/Bash\n- Infrastructure as Code",
			Location:    "Remoto",
			WorkModel:   "remoto",
			CreatedByID: recruiter.ID,
		},
		{
			Title:       "Estagio em Desenvolvimento de Software",
			Description: "Oportunidade de aprendizado pratico para estudantes de TI.\n\nTecnologias: Go, React, TypeScript, PostgreSQL, Docker\nDuracao: 6-12 meses\nBolsa: R$ 2.000 - R$ 3.500/mes\n\nO que voce vai aprender:\n- Desenvolvimento full-stack profissional\n- Boas praticas de engenharia\n- Trabalho em equipe agil\n- Git, Docker e testing\n\nRequisitos:\n- Cursando Ciencia da Computacao ou Engenharia\n- Vontade de aprender\n- Disponibilidade 20h/semana minimo\n\nBeneficios:\n- Mentoria individual\n- Certificado ao fim do programa",
			Location:    "Sao Paulo, SP",
			WorkModel:   "hibrido",
			CreatedByID: recruiter.ID,
		},
	}

	vacancies = append(vacancies, buildAdditionalVacancies(recruiter.ID)...)

	var createdVacancies []models.Vacancy
	for _, v := range vacancies {
		vacancy := ensureVacancy(db, v)
		createdVacancies = append(createdVacancies, vacancy)
	}

	recruiterTwoVacancies := buildSecondRecruiterVacancies(recruiterTwo.ID)
	createdRecruiterTwoVacancies := make([]models.Vacancy, 0, len(recruiterTwoVacancies))
	for _, v := range recruiterTwoVacancies {
		vacancy := ensureVacancy(db, v)
		createdRecruiterTwoVacancies = append(createdRecruiterTwoVacancies, vacancy)
	}

	// candidatos demo se candidatam em vagas iniciais com etapas variadas
	stages := []string{"aplicado", "triagem", "entrevista", "teste", "oferta"}
	for idx, seededCandidate := range createdCandidates {
		maxApplications := 2
		if idx == 0 {
			maxApplications = 3
		}

		for i := 0; i < maxApplications; i++ {
			if i >= len(createdVacancies) {
				break
			}
			ensureApplication(db, seededCandidate.ID, createdVacancies[i].ID, stages[(idx+i)%len(stages)])
		}
	}

	seedVacancyWithSpecificCandidates(db, recruiter.ID, "Platform Engineer Lead - Porto Alegre, RS", createdCandidates, vacancy35CandidateEmails)
	seedCandidateApplicationsForVacancies(db, createdRecruiterTwoVacancies, createdCandidates, recruiterTwoCandidateEmails)
	seedVacancyWithExactCandidates(db, recruiterTwo.ID, "[R2] Solutions Architect - Manaus, AM", createdCandidates, recruiterTwoExactVacancyCandidateEmails)

	seedLogger.Info("seed: dados de exemplo carregados com sucesso",
		slog.String("recruiter", defaultRecruiter.email),
		slog.String("recruiter2", defaultRecruiterTwo.email),
		slog.String("candidate", defaultCandidate.email),
		slog.Int("candidatos", len(createdCandidates)),
		slog.Int("vagas", len(createdVacancies)+len(createdRecruiterTwoVacancies)),
		slog.Int("vagas_recruiter2", len(createdRecruiterTwoVacancies)),
	)
}

func ensureUser(db *gorm.DB, u seedUser) models.User {
	var user models.User
	if err := db.Where("email = ?", u.email).First(&user).Error; err == nil {
		updates := map[string]any{
			"role":             u.role,
			"email_verified":   true,
			"full_name":        u.fullName,
			"phone":            u.phone,
			"location":         u.location,
			"headline":         u.headline,
			"summary":          u.summary,
			"skills":           u.skills,
			"experience_years": u.experienceYears,
			"education":        u.education,
			"portfolio_url":    u.portfolioURL,
			"linkedin_url":     u.linkedinURL,
			"avatar_url":       u.avatarURL,
		}
		db.Model(&user).Updates(updates)
		db.First(&user, user.ID)
		return user
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(u.password), bcrypt.DefaultCost)
	if err != nil {
		seedLogger.Error("seed: erro ao gerar hash de senha", slog.String("email", u.email), slog.String("error", err.Error()))
		return user
	}

	user = models.User{
		Email:           u.email,
		Role:            u.role,
		EmailVerified:   true,
		FullName:        u.fullName,
		Phone:           u.phone,
		Location:        u.location,
		Headline:        u.headline,
		Summary:         u.summary,
		Skills:          u.skills,
		ExperienceYears: u.experienceYears,
		Education:       u.education,
		PortfolioURL:    u.portfolioURL,
		LinkedinURL:     u.linkedinURL,
		AvatarURL:       u.avatarURL,
		PasswordHash:    string(hash),
	}
	if err := db.Create(&user).Error; err != nil {
		seedLogger.Error("seed: erro ao criar usuário", slog.String("email", u.email), slog.String("error", err.Error()))
	}

	return user
}

func ensureVacancy(db *gorm.DB, v models.Vacancy) models.Vacancy {
	var existing models.Vacancy
	if err := db.Where("title = ? AND created_by_id = ?", v.Title, v.CreatedByID).First(&existing).Error; err == nil {
		return existing
	}

	if err := db.Create(&v).Error; err != nil {
		seedLogger.Error("seed: erro ao criar vaga", slog.String("title", v.Title), slog.String("error", err.Error()))
	}

	return v
}

func ensureApplication(db *gorm.DB, userID, vacancyID uint, status string) {
	var existing models.Application
	if err := db.Where("user_id = ? AND vacancy_id = ?", userID, vacancyID).First(&existing).Error; err == nil {
		return
	}

	app := models.Application{UserID: userID, VacancyID: vacancyID, Status: status}
	if err := db.Create(&app).Error; err != nil {
		seedLogger.Error("seed: erro ao criar candidatura", slog.Any("user_id", userID), slog.Any("vacancy_id", vacancyID), slog.String("error", err.Error()))
	}
}

func seedVacancyWithSpecificCandidates(db *gorm.DB, recruiterID uint, vacancyTitle string, candidates []models.User, emails []string) {
	var targetVacancy models.Vacancy
	if err := db.Where("title = ? AND created_by_id = ?", vacancyTitle, recruiterID).First(&targetVacancy).Error; err != nil {
		seedLogger.Warn("seed: vaga alvo nao encontrada para vincular candidatos", slog.String("title", vacancyTitle), slog.String("error", err.Error()))
		return
	}

	byEmail := make(map[string]models.User, len(candidates))
	for _, candidate := range candidates {
		byEmail[candidate.Email] = candidate
	}

	stages := []string{"entrevista", "aplicado", "aplicado", "aplicado", "aplicado"}
	for idx, email := range emails {
		candidate, found := byEmail[email]
		if !found {
			seedLogger.Warn("seed: candidato nao encontrado para vaga alvo", slog.String("email", email), slog.String("title", vacancyTitle))
			continue
		}

		stage := "aplicado"
		if idx < len(stages) {
			stage = stages[idx]
		}

		ensureApplication(db, candidate.ID, targetVacancy.ID, stage)
	}
}

func seedCandidateApplicationsForVacancies(db *gorm.DB, vacancies []models.Vacancy, candidates []models.User, emails []string) {
	if len(vacancies) == 0 || len(candidates) == 0 || len(emails) == 0 {
		return
	}

	byEmail := make(map[string]models.User, len(candidates))
	for _, candidate := range candidates {
		byEmail[candidate.Email] = candidate
	}

	stages := []string{"aplicado", "triagem", "entrevista", "teste", "oferta"}
	for vacancyIndex, vacancy := range vacancies {
		applicationsPerVacancy := 3
		if vacancyIndex%5 == 0 {
			applicationsPerVacancy = 4
		}

		for i := 0; i < applicationsPerVacancy && i < len(emails); i++ {
			email := emails[(vacancyIndex+i)%len(emails)]
			candidate, found := byEmail[email]
			if !found {
				continue
			}

			stage := stages[(vacancyIndex+i)%len(stages)]
			ensureApplication(db, candidate.ID, vacancy.ID, stage)
		}
	}
}

func seedVacancyWithExactCandidates(db *gorm.DB, recruiterID uint, vacancyTitle string, candidates []models.User, emails []string) {
	var targetVacancy models.Vacancy
	if err := db.Where("title = ? AND created_by_id = ?", vacancyTitle, recruiterID).First(&targetVacancy).Error; err != nil {
		seedLogger.Warn("seed: vaga alvo exata nao encontrada", slog.String("title", vacancyTitle), slog.String("error", err.Error()))
		return
	}

	byEmail := make(map[string]models.User, len(candidates))
	for _, candidate := range candidates {
		byEmail[candidate.Email] = candidate
	}

	allowedCandidateIDs := make([]uint, 0, len(emails))
	stages := []string{"entrevista", "triagem", "teste", "oferta", "aplicado"}
	for idx, email := range emails {
		candidate, found := byEmail[email]
		if !found {
			continue
		}

		allowedCandidateIDs = append(allowedCandidateIDs, candidate.ID)

		stage := "aplicado"
		if idx < len(stages) {
			stage = stages[idx]
		}

		ensureApplicationWithStatus(db, candidate.ID, targetVacancy.ID, stage)
	}

	if len(allowedCandidateIDs) > 0 {
		db.Where("vacancy_id = ? AND user_id NOT IN ?", targetVacancy.ID, allowedCandidateIDs).Delete(&models.Application{})
	}
}

func ensureApplicationWithStatus(db *gorm.DB, userID, vacancyID uint, status string) {
	var existing models.Application
	if err := db.Where("user_id = ? AND vacancy_id = ?", userID, vacancyID).First(&existing).Error; err == nil {
		if existing.Status != status {
			db.Model(&existing).Update("status", status)
		}
		return
	}

	app := models.Application{UserID: userID, VacancyID: vacancyID, Status: status}
	if err := db.Create(&app).Error; err != nil {
		seedLogger.Error("seed: erro ao criar candidatura com status", slog.Any("user_id", userID), slog.Any("vacancy_id", vacancyID), slog.String("error", err.Error()))
	}
}

func buildAdditionalVacancies(recruiterID uint) []models.Vacancy {
	titles := []string{
		"Backend Go Engineer",
		"Frontend React Engineer",
		"Fullstack TypeScript Engineer",
		"Data Engineer",
		"Mobile Flutter Engineer",
		"Platform Engineer",
		"QA Automation Engineer",
		"Cloud Security Engineer",
	}

	techStacks := []string{
		"Go, PostgreSQL, Redis, Docker, Kubernetes",
		"React, TypeScript, Vite, Cypress, Tailwind CSS",
		"TypeScript, Node, React, PostgreSQL, Docker",
		"Python, SQL, Airflow, PostgreSQL, AWS",
		"Flutter, Dart, Firebase, REST API, CI/CD",
		"Go, Terraform, Kubernetes, GitHub Actions, Prometheus",
		"Cypress, Playwright, Jest, TypeScript, GitHub Actions",
		"AWS, Terraform, Docker, Kubernetes, Python",
	}

	levels := []string{"Junior", "Pleno", "Senior", "Especialista", "Lead"}
	locations := []string{"Sao Paulo, SP", "Rio de Janeiro, RJ", "Belo Horizonte, MG", "Curitiba, PR", "Porto Alegre, RS"}
	workModels := []string{"remoto", "hibrido", "presencial", "remoto", "hibrido"}

	vacancies := make([]models.Vacancy, 0, 40)
	for i, title := range titles {
		for j, location := range locations {
			level := levels[(i+j)%len(levels)]
			workModel := workModels[j%len(workModels)]
			salaryMin := 6000 + (i * 900) + (j * 450)
			salaryMax := salaryMin + 3500 + (i * 300)

			description := fmt.Sprintf(
				"Posicao para %s com foco em produto digital e escala.\n\nTecnologias: %s\nExperiencia minima: %s\nSalario: R$ %d - R$ %d/mes\n\nResponsabilidades:\n- Desenvolver features com qualidade\n- Escrever testes automatizados\n- Participar de code reviews\n- Colaborar com produto e design\n\nBeneficios:\n- Plano de saude\n- VR/VA\n- Auxilio home office",
				title,
				techStacks[i%len(techStacks)],
				level,
				salaryMin,
				salaryMax,
			)

			vacancies = append(vacancies, models.Vacancy{
				Title:       fmt.Sprintf("%s %s - %s", title, level, location),
				Description: description,
				Location:    location,
				WorkModel:   workModel,
				CreatedByID: recruiterID,
			})
		}
	}

	return vacancies
}

func buildSecondRecruiterVacancies(recruiterID uint) []models.Vacancy {
	titles := []string{
		"Staff Backend Engineer",
		"Senior Frontend Engineer",
		"Site Reliability Engineer",
		"Data Platform Engineer",
		"Security Engineer AppSec",
		"Product Analytics Engineer",
		"DevEx Engineer",
		"Mobile Platform Engineer",
		"AI Integration Engineer",
		"Machine Learning Engineer",
		"Cloud Cost Optimization Engineer",
		"QA Performance Engineer",
		"Platform Observability Engineer",
		"Integration Engineer",
		"Solutions Architect",
	}

	locations := []string{"Recife, PE", "Florianopolis, SC", "Brasilia, DF", "Goiania, GO", "Manaus, AM"}
	workModels := []string{"remoto", "hibrido", "presencial", "remoto", "hibrido"}
	techStacks := []string{
		"Go, PostgreSQL, Kafka, Docker, Kubernetes",
		"React, TypeScript, Next.js, Jest, Cypress",
		"Terraform, AWS, Prometheus, Grafana, ArgoCD",
		"Python, SQL, Airflow, dbt, BigQuery",
		"Node.js, Go, OpenAPI, OAuth2, Redis",
	}

	vacancies := make([]models.Vacancy, 0, len(titles))
	for i, title := range titles {
		location := locations[i%len(locations)]
		workModel := workModels[i%len(workModels)]
		techStack := techStacks[i%len(techStacks)]
		salaryMin := 9000 + (i * 700)
		salaryMax := salaryMin + 5500

		description := fmt.Sprintf(
			"Vaga para %s com foco em crescimento de produto e estabilidade operacional.\n\nTecnologias: %s\nExperiencia minima: 4+ anos\nSalario: R$ %d - R$ %d/mes\n\nResponsabilidades:\n- Construir e evoluir servicos criticos\n- Melhorar observabilidade e qualidade\n- Atuar com produto e design\n- Apoiar padroes de engenharia\n\nBeneficios:\n- Plano de saude\n- Participacao nos resultados\n- Auxilio educacao",
			title,
			techStack,
			salaryMin,
			salaryMax,
		)

		vacancies = append(vacancies, models.Vacancy{
			Title:       fmt.Sprintf("[R2] %s - %s", title, location),
			Description: description,
			Location:    location,
			WorkModel:   workModel,
			CreatedByID: recruiterID,
		})
	}

	return vacancies
}
