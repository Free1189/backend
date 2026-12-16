package config

import (
	"os"  // os.Getenv: lê variáveis de ambiente (as que vêm do .env)
	"fmt" // fmt.Sprintf: monta um texto encaixando variáveis nos %s
	"github.com/Free1189/backend/schemas" // nossas structs (ex.: Opening), que viram tabelas
	"gorm.io/driver/postgres"             // driver: ensina o GORM a falar com o Postgres
	"gorm.io/gorm"                        // o ORM: traduz structs Go <-> tabelas SQL
)

// InitializeSQL conecta no Postgres, cria/atualiza as tabelas e devolve a conexão.
// Retorna (*gorm.DB, error): ou a conexão pronta, ou o erro que impediu a conexão.
func InitializeSQL() (*gorm.DB, error){
	// Logger com prefixo "postgres", para sabermos de onde veio cada mensagem.
	logger := GetLogger("postgres")

	// PASSO 1: pegar os dados de conexão do .env.
	// O nome entre aspas precisa ser IGUAL ao nome da variável no .env.
	// Se a variável não existir, os.Getenv devolve "" (texto vazio), sem dar erro.
	host := os.Getenv("HOST")         // onde o banco está (localhost = seu PC)
	user := os.Getenv("USER_DB")      // usuário do Postgres (ferreira)
	db_name := os.Getenv("DBNAME")    // qual banco usar (api)
	password := os.Getenv("PASSWORD") // senha do usuário
	port := os.Getenv("PORT")         // porta do Postgres (padrão 5432)

	// PASSO 2: juntar tudo num texto só, o DSN (Data Source Name).
	// Cada %s é substituído pela variável correspondente, NA ORDEM em que aparecem.
	// As palavras antes do "=" (host, user, dbname...) são as que o Postgres entende.
	// sslmode=disable: não usar conexão criptografada (ok para banco local).
	dns := fmt.Sprintf("host=%s user=%s dbname=%s password=%s port=%s sslmode=disable", host, user, db_name, password, port)

	// PASSO 3: abrir a conexão.
	// postgres.Open(dns) prepara o driver com o endereço;
	// gorm.Open usa esse driver e devolve o "db", que usaremos para todas as consultas.
	db, err := gorm.Open(postgres.Open(dns),&gorm.Config{})
	if err != nil{
		// Falhou (senha errada, banco desligado, banco não existe...):
		// registra o erro e devolve para quem chamou (config.Init) decidir o que fazer.
		logger.Errf("erro na DB: %s", err)
		return nil,err
	}

	// PASSO 4: criar/atualizar as tabelas a partir das structs.
	// O GORM olha a struct Opening e cria a tabela "openings" se ela não existir,
	// ou adiciona colunas novas se você incluir campos na struct.
	// Ele NÃO apaga colunas nem dados existentes.
	err = db.AutoMigrate(&schemas.Opening{})
	if err != nil{
		logger.Errf("sqlite automigrate error: %s", err)
		return nil, err
	}

	// Tudo certo: devolve a conexão e nil (nil = "nenhum erro").
	return db, nil
}
