package web

type Item struct {
	Titulo string
	Texto  string
	Icone  string
}

type Numero struct{ Valor, Rotulo string }

type Dominio struct {
	Titulo    string
	Texto     string
	Entidades []string
}

type Pagina struct {
	Recursos    []Item
	Passos      []Item
	Numeros     []Numero
	Tecnologias []Item
	Email       string
	Ano         int
	Dominios    []Dominio
}

var Conteudo = Pagina{
	Email: "",
	Ano:   2026,
	Numeros: []Numero{
		{"3", "espécies atendidas"},
		{"RFID", "leitura de brincos em lote"},
		{"GTA", "integrada ao cadastro"},
		{"IFCE", "raízes acadêmicas"},
	},
	Recursos: []Item{
		{Titulo: "Cadastro por espécie", Icone: "cadastro", Texto: "Bovinos, caprinos e ovinos com categoria, raça, origem e situação de cada animal."},
		{Titulo: "Captura por RFID", Icone: "rfid", Texto: "Registre lotes de animais lendo os brincos e confirme o cadastro depois, com calma."},
		{Titulo: "Pesagens e desmame", Icone: "pesagem", Texto: "Acompanhe o ganho de peso e o desempenho de cada animal no desmame."},
		{Titulo: "Sanidade", Icone: "sanidade", Texto: "Ocorrências, tratamentos, doses, carências de abate e leite e próxima aplicação."},
		{Titulo: "Exames", Icone: "exames", Texto: "Brucelose, tuberculose, CAE, Maedi-Visna, febre aftosa, exames de sangue e fezes."},
		{Titulo: "Genealogia e reprodução", Icone: "genealogia", Texto: "Cobertura, inseminação, diagnóstico de gestação, partos e abortos ligados à linhagem."},
		{Titulo: "GTA e movimentações", Icone: "gta", Texto: "Compra, venda, transferência e empréstimo reprodutivo com a GTA associada."},
		{Titulo: "Produção", Icone: "producao", Texto: "Leite, lã e couro registrados por animal ao longo do tempo."},
		{Titulo: "Abate e descarte", Icone: "descarte", Texto: "Encerre o ciclo do animal informando o motivo, e o status é atualizado sozinho."},
		{Titulo: "Clima e alertas", Icone: "clima", Texto: "Previsão do tempo local de hoje e futura, avisos limites pensados para o rebanho da sua região."},
	},
	Passos: []Item{
		{Titulo: "Cadastre a propriedade", Texto: "Informe a propriedade, os talhões e quem da equipe pode editar."},
		{Titulo: "Identifique os animais", Texto: "Registre um a um ou leia os brincos RFID de um lote inteiro."},
		{Titulo: "Registre o dia a dia", Texto: "Pesagens, vacinas, exames, coberturas e produção entram no histórico do animal."},
		{Titulo: "Emita e consulte", Texto: "Acompanhe GTAs, movimentações e o histórico completo, quando precisar comprovar."},
	},
	Tecnologias: []Item{
		{Titulo: "Kotlin 2+", Icone: "kotlin", Texto: "Código mais enxuto e seguro contra nulos, usado em todo o backend e no app Android, o que reaproveita conhecimento e modelos."},
		{Titulo: "Java 21+", Icone: "java", Texto: "Base do backend: a JVM moderna dá desempenho estável, threads virtuais e um ecossistema maduro para um sistema que precisa ser confiável."},
		{Titulo: "Spring Boot 4+", Icone: "spring", Texto: "Estrutura da API: configuração, injeção de dependências, inversão de controle, acesso a dados e observabilidade prontos para produção."},
		{Titulo: "Spring Security", Icone: "security", Texto: "Autenticação, autorização e sessão: define quem da equipe pode ver e editar os dados de forma granular a partir de propriedades."},
		{Titulo: "PostgreSQL", Icone: "postgresql", Texto: "Banco de dados: guarda animais, histórico sanitário, genealogia, GTAs e tudo mais com integridade relacional e fornece acesso ao georreferenciamento."},
		{Titulo: "Redis", Icone: "redis", Texto: "Cache e dados temporários em memória, principalmente para cibersegurança para respostas rápidas mesmo com conexão ruim no campo."},
		{Titulo: "Android nativo", Icone: "android", Texto: "App em Kotlin para uso no campo: leitura de brincos RFID, uso de câmera, manejo por meio do próprio celular e sem depender da internet."},
		{Titulo: "Go", Icone: "go", Texto: "Serviços leves, legíveis e rápidos, como esta página de apresentação: um único binário, fácil de publicar e de manter em qualquer servidor ou nuvem."},
	},
	Dominios: []Dominio{
		{Titulo: "Usuários e conformidade", Texto: "Quem acessa o sistema, com qual papel e em qual propriedade, com trilha de auditoria e consentimentos da LGPD.",
			Entidades: []string{"Usuário", "Papel", "Vínculo com propriedade", "Dispositivo", "Auditoria", "Consentimento", "Arquivos"}},
		{Titulo: "Propriedade e território", Texto: "A fazenda com seus talhões e glebas georreferenciados, forrageiras e tipo de produção: corte, leite, lã, misto ou reprodução.",
			Entidades: []string{"Propriedade", "Talhão", "Gleba", "Endereço", "Forrageira"}},
		{Titulo: "Rebanho", Texto: "Cadastro único de animais, com especialização para bovinos, caprinos e ovinos.",
			Entidades: []string{"Animal", "Bovino", "Caprino", "Ovino", "Identificação", "Pesagem"}},
		{Titulo: "Sanidade e exames", Texto: "Ocorrências, tratamentos e eventos sanitários com carência de abate e leite, além dos exames oficiais e laboratoriais.",
			Entidades: []string{"Ocorrência sanitária", "Tratamento", "Evento sanitário", "Exame"}},
		{Titulo: "Reprodução e genealogia", Texto: "Coberturas, inseminações, partos e abortos ligados à linhagem de cada animal.",
			Entidades: []string{"Genealogia", "Evento reprodutivo", "Cobertura", "Parto"}},
		{Titulo: "Movimentação e GTA", Texto: "Compra, venda, transferência e empréstimo reprodutivo, sempre com a GTA associada.",
			Entidades: []string{"Movimentação", "GTA", "Origem e destino"}},
		{Titulo: "Produção e encerramento", Texto: "Leite, lã e couro por animal ao longo do tempo, e o fim do ciclo por abate ou descarte.",
			Entidades: []string{"Produção", "Tosquia", "Abate ou descarte"}},
		{Titulo: "Lotes e insumos", Texto: "Lotes sanitários, nutricionais, comerciais e de transporte, e o estoque de insumos com validade e carência.",
			Entidades: []string{"Lote", "Animal no lote", "Insumo", "Lote de insumo"}},
		{Titulo: "Clima", Texto: "Condições atuais e previsão por localização, com alertas de calor, frio, chuva e seca para o rebanho.",
			Entidades: []string{"Localização", "Clima atual", "Previsão", "Alerta"}},
	},
}
