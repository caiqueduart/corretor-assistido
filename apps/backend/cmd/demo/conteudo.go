package main

// Conteúdo fictício da demonstração. As redações são montadas parágrafo a parágrafo
// (introdução, desenvolvimento e conclusão), escolhendo para cada parte uma versão
// mais forte, média ou mais fraca conforme o nível do aluno. As versões média e
// fraca têm desvios que o motor simulado reconhece (acentos, "mais" no lugar de
// "mas", vírgulas e marcas da fala como "pra" e "cê"), para a revisão e as
// métricas terem o que mostrar. Nomes e matrículas são inventados.

type alunoDemo struct {
	matricula string
	turma     string
	grupo     string
	nome      string // só para a lista de chamada local (fictício)
	nivel     int    // 0 = escreve bem, 1 = médio, 2 = com mais dificuldade
}

var alunosDemo = []alunoDemo{
	// 9º A: correção convencional (Paula)
	{"2026091001", "9º A", "Urbano", "Ana Clara Moreira", 0},
	{"2026091002", "9º A", "Rural", "Bruno Henrique Lima", 2},
	{"2026091003", "9º A", "Urbano", "Carolina Duarte", 1},
	{"2026091004", "9º A", "Migrante de outra região", "Davi Albuquerque", 1},
	{"2026091005", "9º A", "Quilombola", "Eduarda Nogueira", 2},
	{"2026091006", "9º A", "Rural", "Felipe Aragão", 1},
	{"2026091007", "9º A", "Não informado", "Gabriela Prates", 0},
	{"2026091008", "9º A", "Urbano", "Heitor Campos", 2},
	{"2026091009", "9º A", "Bilíngue / outra língua materna", "Isabela Yamamoto", 1},
	{"2026091010", "9º A", "Quilombola", "João Pedro Siqueira", 1},
	// 3ª série A: modelo ENEM (João)
	{"2026301001", "3ª série A", "Urbano", "Kauã Ferreira", 0},
	{"2026301002", "3ª série A", "Rural", "Larissa Conceição", 1},
	{"2026301003", "3ª série A", "Urbano", "Matheus Rocha", 1},
	{"2026301004", "3ª série A", "Quilombola", "Nicole Santana", 2},
	{"2026301005", "3ª série A", "Rural", "Otávio Brandão", 2},
	{"2026301006", "3ª série A", "Urbano", "Pietra Monteiro", 0},
	{"2026301007", "3ª série A", "Migrante de outra região", "Rafael Ventura", 1},
	{"2026301008", "3ª série A", "Rural", "Sofia Bezerra", 1},
	{"2026301009", "3ª série A", "Não informado", "Thiago Peixoto", 2},
	{"2026301010", "3ª série A", "Urbano", "Valentina Assis", 0},
	// 3ª série B: modelo ENEM (João)
	{"2026302001", "3ª série B", "Rural", "Arthur Pimentel", 1},
	{"2026302002", "3ª série B", "Urbano", "Beatriz Fontes", 0},
	{"2026302003", "3ª série B", "Urbano", "Caio Mendonça", 1},
	{"2026302004", "3ª série B", "Quilombola", "Daniela Freitas", 2},
	{"2026302005", "3ª série B", "Migrante de outra região", "Enzo Cardoso", 1},
	{"2026302006", "3ª série B", "Urbano", "Fernanda Lacerda", 0},
	{"2026302007", "3ª série B", "Bilíngue / outra língua materna", "Gustavo Okada", 1},
	{"2026302008", "3ª série B", "Rural", "Helena Vasconcelos", 2},
	{"2026302009", "3ª série B", "Urbano", "Igor Tavares", 0},
	{"2026302010", "3ª série B", "Quilombola", "Júlia Nascimento", 1},
}

// Códigos conhecidos para demonstrar a Área do aluno.
var codigosDemo = map[string]string{
	"2026301010": "DEMO-0001", // 3ª A: devolutiva do ENEM pronta e proposta aberta ainda sem entrega
	"2026301006": "DEMO-0002", // 3ª A: enviou a redação da proposta aberta e ainda pode trocar o texto
	"2026091001": "DEMO-0003", // 9º A: devolutivas da correção convencional
}

type propostaDemo struct {
	tema      string
	genero    string
	enunciado string
	turmas    []string
	prazoDias int // em relação a hoje
	encerrada bool
	enem      bool // modalidade ENEM; as demais usam a correção convencional
	criadaHa  int  // dias atrás
	// blocos: uma lista de versões para cada parte do texto (0 = forte, 1 = média, 2 = fraca).
	blocos [][]string
	// plano: a situação da entrega de cada aluno, na ordem da turma (vazio = sem entrega).
	plano []string
	// reescritas: quantos dos primeiros alunos com devolutiva entregam a 2ª versão.
	reescritas int
	// excedente: parágrafo a mais escrito só por alunoExcedente (o texto passa das 30 linhas).
	excedente, alunoExcedente string
}

var propostasDemo = []propostaDemo{
	{
		tema:      "Caminhos para combater a desinformação entre os jovens",
		genero:    "Dissertativo-argumentativo",
		enunciado: "A partir dos textos motivadores e dos seus conhecimentos, redija um texto dissertativo-argumentativo em modalidade escrita formal da língua portuguesa sobre o tema \"Caminhos para combater a desinformação entre os jovens\". Selecione, organize e relacione argumentos em defesa de um ponto de vista e elabore uma proposta de intervenção que respeite os direitos humanos.",
		turmas:    []string{"3ª série A", "3ª série B"},
		prazoDias: -24, encerrada: true, enem: true, criadaHa: 38,
		plano: []string{
			devolvida, devolvida, devolvida, devolvida, devolvida, devolvida, devolvida, devolvida, devolvida, devolvida,
			devolvida, devolvida, devolvida, devolvida, devolvida, devolvida, devolvida, devolvida, devolvida, devolvida,
		},
		reescritas:     4,
		alunoExcedente: "2026302009",
		excedente:      "Vale lembrar, ainda, que a desinformação não atinge apenas os jovens. Pais, avós e professores também recebem mensagens falsas todos os dias e, muitas vezes, são eles que as repassam aos mais novos. Por isso, qualquer solução precisa envolver a comunidade escolar inteira, com campanhas que alcancem as famílias e os grupos de mensagens dos bairros, e não apenas os estudantes em sala de aula. Somente com esse esforço coletivo será possível reconstruir a confiança na informação de qualidade.",
		blocos: [][]string{
			{
				"Na obra \"1984\", George Orwell descreve uma sociedade em que a verdade é fabricada por quem detém o poder. Fora da ficção, o Brasil contemporâneo enfrenta um problema semelhante: a desinformação circula com velocidade entre os jovens, que passam horas nas redes sociais. Esse cenário decorre, sobretudo, da falta de educação midiática nas escolas e do modelo de negócio das plataformas digitais.",
				"A desinformação é um dos grandes desafios do Brasil atual, especialmente entre os jovens, que usam as redes sociais todos os dias. Muitas vezes eles compartilham noticias falsas sem perceber, o que prejudica a sociedade. Isso acontece por causa da falta de orientação na escola e tambem porque as plataformas incentivam conteúdos chamativos.",
				"Hoje em dia a desinformação ta em todo lugar e os jovens são os que mais caem nas noticias falsas. Na minha opinião o problema é sério, porque cê abre o celular e ja aparece um monte de mentira. Isso precisa mudar.",
			},
			{
				"Em primeiro lugar, a escola brasileira ainda trata a leitura de notícias como um conteúdo secundário. Segundo pesquisa da Unesco, menos da metade dos estudantes sabe diferenciar um fato de uma opinião em textos jornalísticos. Sem ferramentas para checar a fonte, a data e o autor de uma publicação, o jovem torna-se vulnerável a boatos que reforçam preconceitos e colocam vidas em risco, como ocorreu com as falsas curas divulgadas durante a pandemia.",
				"Em primeiro lugar, a escola não ensina os alunos a checar as informações. Segundo pesquisas, a maioria dos jovens ja compartilhou uma notícia falsa sem saber. Durante a pandemia, por exemplo, circularam receitas falsas que colocaram vidas em risco, mais muitas pessoas acreditaram porque a mensagem vinha de alguem conhecido.",
				"Primeiro a escola não ensina nada sobre isso. Os alunos não sabem o que é verdade e o que é mentira, e as vezes acreditam em tudo que chega no grupo da familia. Na pandemia teve muita mentira sobre remédio.",
			},
			{
				"Além disso, os algoritmos das redes sociais priorizam publicações que geram engajamento, independentemente de sua veracidade. Dessa forma, conteúdos sensacionalistas alcançam milhões de pessoas em poucas horas, enquanto as correções chegam a poucos. Como afirma o sociólogo Zygmunt Bauman, vivemos tempos líquidos, nos quais a velocidade importa mais que a reflexão, e essa lógica favorece quem lucra com a mentira.",
				"Além disso, as redes sociais mostram mais as publicações que dão curtidas e comentários. Dessa forma, uma mentira chamativa chega a muita gente rapido, porem a correção quase ninguem vê. As empresas ganham dinheiro com isso e por esse motivo não se esforçam para resolver o problema.",
				"Alem disso as redes sociais só mostram o que dá like. Ninguem confere nada antes de mandar pra frente. As empresas ganham dinheiro e não ligam.",
			},
			{
				"Portanto, para combater a desinformação entre os jovens, o Ministério da Educação deve incluir a educação midiática no currículo do ensino médio, por meio de oficinas semanais de checagem de fatos, a fim de formar leitores críticos. Paralelamente, o Congresso Nacional precisa exigir das plataformas relatórios de transparência sobre seus algoritmos. Assim, a verdade deixará de ser, como em Orwell, um produto de poucos.",
				"Portanto, o governo deve ensinar educação midiática nas escolas por meio de aulas sobre checagem de notícias, a fim de que os jovens aprendam a desconfiar de mensagens sem fonte. Além disso, as famílias também precisam conversar sobre o que circula nos grupos, para que ninguem caia em golpes.",
				"Então a solução é a escola ensinar sobre isso e as pessoas pararem de compartilhar sem ler. Cada um tem que fazer a sua parte.",
			},
		},
	},
	{
		tema:      "Os desafios da mobilidade urbana no Brasil",
		genero:    "Dissertativo-argumentativo",
		enunciado: "Com base nos textos motivadores, redija um texto dissertativo-argumentativo sobre os desafios da mobilidade urbana no Brasil. Apresente argumentos consistentes e uma proposta de intervenção detalhada, com agente, ação, meio e finalidade.",
		turmas:    []string{"3ª série A"},
		prazoDias: 2, enem: true, criadaHa: 9,
		// O último aluno (DEMO-0001) ainda não entregou.
		plano: []string{devolvida, devolvida, parcial, quase, nova, pendente + "-aluno", falhou, pendente, devolvida},
		blocos: [][]string{
			{
				"A Constituição Federal de 1988 garante a todos os cidadãos o direito de ir e vir. Na prática, porém, milhões de brasileiros perdem horas por dia em ônibus lotados e congestionamentos, sobretudo nas periferias das grandes cidades. Esse quadro está ligado ao modelo de cidade pensado para o automóvel e à falta de investimento contínuo em transporte coletivo.",
				"A mobilidade urbana é um dos maiores problemas das cidades brasileiras. Todos os dias milhões de pessoas pegam onibus lotados e perdem muito tempo no trânsito, principalmente quem mora longe do centro. Isso acontece porque as cidades foram pensadas para os carros e porque falta investimento no transporte público.",
				"Todo dia eu pego o onibus antes das seis horas pra chegar na escola. O trânsito no Brasil é muito ruim e as pessoas sofrem bastante com isso, principalmente quem mora longe.",
			},
			{
				"Em primeiro lugar, a priorização do carro particular produziu cidades espalhadas e desiguais. Segundo dados do IBGE, o trabalhador da periferia gasta, em média, mais de duas horas por dia no deslocamento, tempo que poderia ser dedicado ao estudo, ao lazer e à família. Desse modo, a falta de mobilidade aprofunda a desigualdade social, porque limita o acesso a empregos e serviços.",
				"Em primeiro lugar, as cidades cresceram para os lados e as pessoas mais pobres foram morar longe do trabalho. Segundo o IBGE, muita gente gasta mais de duas horas por dia no caminho. Esse tempo faz falta para o estudo e para a familia, e por isso a mobilidade ruim aumenta a desigualdade.",
				"O primeiro problema é que as pessoas moram muito longe. Cê imagina acordar cinco horas pra estudar e ainda chegar atrasado. Isso cansa muito e atrapalha a vida.",
			},
			{
				"Além disso, o transporte coletivo sofre com tarifas altas e baixa qualidade. Muitos municípios dependem apenas de ônibus, sem integração com metrô, trens ou ciclovias, o que torna o sistema lento e caro. Por outro lado, experiências como o BRT de Curitiba mostram que corredores exclusivos e integração tarifária reduzem o tempo de viagem e atraem usuários que antes usavam o carro.",
				"Além disso, a passagem é cara e o serviço é ruim. Em muitas cidades só existe onibus, sem metrô nem ciclovias seguras, por isso as viagens demoram. Porem, cidades como Curitiba mostram que corredores exclusivos ajudam a melhorar o transporte.",
				"Alem disso a passagem é cara e o onibus as vezes nem passa quando chove. Tambem faltam ciclovias. Ninguem aguenta mais.",
			},
			{
				"Portanto, para superar os desafios da mobilidade urbana, o Ministério das Cidades, em parceria com as prefeituras, deve financiar corredores exclusivos de ônibus e ciclovias integradas, por meio de recursos do Fundo Nacional de Desenvolvimento Urbano, a fim de reduzir o tempo de deslocamento da população. Além disso, cabe aos municípios adotar a tarifa integrada, para que o transporte público seja, de fato, um direito de todos.",
				"Portanto, as prefeituras devem criar corredores de onibus e ciclovias por meio de investimentos do governo federal, a fim de diminuir o tempo que as pessoas passam no trânsito. Assim, a mobilidade vai melhorar para todos.",
				"Então o governo deveria investir em mais onibus e ciclovias. Assim a vida das pessoas ia melhorar.",
			},
		},
	},
	{
		tema:      "Saúde mental dos estudantes em debate",
		genero:    "Dissertativo-argumentativo",
		enunciado: "Redija um texto dissertativo-argumentativo sobre os desafios para cuidar da saúde mental dos estudantes no Brasil. Defenda um ponto de vista e elabore uma proposta de intervenção que respeite os direitos humanos.",
		turmas:    []string{"3ª série B"},
		prazoDias: -3, enem: true, criadaHa: 17,
		plano: []string{devolvida, devolvida, devolvida, devolvida, devolvida, devolvida, parcial, nova, pendente + "-aluno"},
		blocos: [][]string{
			{
				"Segundo a Organização Mundial da Saúde, a depressão e a ansiedade estão entre as principais causas de adoecimento entre adolescentes. No Brasil, a pressão por desempenho, a exposição constante às redes sociais e a falta de acolhimento nas escolas tornam o cuidado com a saúde mental dos estudantes um desafio urgente, que ainda é tratado como tabu.",
				"A saúde mental dos estudantes é um assunto cada vez mais importante no Brasil. Muitos jovens sofrem com ansiedade e depressão por causa da pressão dos estudos e das redes sociais, mais pouca gente fala sobre isso nas escolas.",
				"Hoje em dia muitos alunos tem ansiedade. Na minha opinião a escola cobra demais e ninguem pergunta se o aluno ta bem.",
			},
			{
				"Em primeiro lugar, a cultura da alta performance faz do vestibular uma fonte permanente de angústia. Pesquisas da Fiocruz indicam que mais de um terço dos estudantes do ensino médio relata sintomas de ansiedade em períodos de provas. Quando o valor de um jovem é medido apenas por notas, o fracasso parece definitivo, e o sofrimento passa a ser vivido em silêncio.",
				"Em primeiro lugar, a pressão do vestibular deixa muitos alunos ansiosos. Pesquisas mostram que boa parte dos estudantes tem sintomas de ansiedade na época das provas. Tambem há a cobrança da familia, que quer ver boas notas, e isso aumenta o medo de errar.",
				"Primeiro tem a pressão das provas. Cê estuda o ano inteiro e no final parece que tudo depende de um dia so. A familia tambem cobra muito.",
			},
			{
				"Além disso, as redes sociais criam padrões de felicidade e sucesso inalcançáveis. A comparação constante com vidas aparentemente perfeitas alimenta sentimentos de inadequação, enquanto o uso excessivo do celular prejudica o sono e a concentração. Dessa forma, o ambiente digital, que poderia aproximar, contribui para o isolamento de muitos jovens.",
				"Além disso, as redes sociais fazem os jovens se compararem com os outros o tempo todo. Isso causa tristeza e baixa autoestima, porque parece que a vida de todo mundo é perfeita. O uso do celular até tarde tambem atrapalha o sono.",
				"Alem disso tem as redes sociais. Todo mundo posta so coisa boa e a gente se sente mal. E ainda fica no celular ate tarde.",
			},
			{
				"Portanto, o Ministério da Educação, em parceria com o Ministério da Saúde, deve garantir psicólogos em todas as escolas públicas, conforme prevê a Lei 13.935/2019, por meio de convênios com as unidades básicas de saúde, a fim de oferecer acolhimento contínuo aos estudantes. Além disso, as escolas devem promover rodas de conversa sobre saúde mental, para que o tema deixe de ser tabu.",
				"Portanto, o governo deve colocar psicólogos nas escolas por meio de parcerias com os postos de saúde, a fim de ajudar os alunos que estão sofrendo. As escolas também podem fazer rodas de conversa sobre o assunto.",
				"Então as escolas precisam ter psicólogo e conversar mais com os alunos. Assim fica melhor pra todo mundo.",
			},
		},
	},
	{
		tema:      "O acesso ao esporte nas escolas públicas",
		genero:    "Dissertativo-argumentativo",
		enunciado: "Redija um texto dissertativo-argumentativo sobre os desafios para garantir o acesso ao esporte nas escolas públicas brasileiras, com proposta de intervenção.",
		turmas:    []string{"3ª série A", "3ª série B"},
		prazoDias: 20, enem: true, criadaHa: 1,
	},
	{
		tema:      "Uma memória da minha família",
		genero:    "Relato",
		enunciado: "Converse com alguém da sua família e relate uma memória marcante dessa pessoa. Conte onde aconteceu, quem estava lá e por que essa história é importante para vocês.",
		turmas:    []string{"9º A"},
		prazoDias: 12, criadaHa: 6,
		plano: []string{devolvida, devolvida, devolvida, parcial, quase, nova, pendente + "-aluno", pendente},
		blocos: [][]string{
			{
				"Minha avó Lurdes nasceu num sítio no interior de Minas Gerais. Quando eu pedi que ela me contasse uma memória marcante, ela sorriu e disse que a história mais bonita da vida dela começou com um rádio.",
				"Minha avó contou uma historia que eu nunca vou esquecer. Ela morava num sítio e ia pra escola a pé todo sabado de manhã.",
				"Minha avó morava num sitio e contou uma historia pra mim. Derrepente ela começou a chorar de saudade.",
			},
			{
				"Naquela época, ninguém da casa sabia ler. Um dia, o pai dela trocou uma saca de feijão por um rádio usado, e a família inteira passou a se reunir à noite para ouvir as notícias e as músicas. Foi ouvindo o locutor que ela decidiu aprender a ler, usando jornais velhos que pegava na venda da cidade.",
				"Ninguem na casa sabia ler, porem ela não desistiu. Quando o pai dela comprou o primeiro rádio, todo mundo da familia se juntava pra ouvir as noticias e foi assim que ela quis aprender a ler com um jornal velho.",
				"Na casa dela ninguem sabia ler. Ai o pai comprou um radio e todo mundo ouvia junto. Cê acredita que ela aprendeu a ler sozinha com um jornal velho?",
			},
			{
				"Hoje, aos setenta e oito anos, ela diz que estudar foi a coisa mais difícil e mais bonita que fez. Depois dessa conversa, entendi por que ela guarda os livros com tanto cuidado e por que sempre me pergunta o que estou lendo.",
				"Hoje ela fala que estudar foi a coisa mais dificil e mais bonita da vida dela. Eu fiquei orgulhoso de ouvir essa historia da minha familia.",
				"Eu gostei muito da historia. Foi um dia inesquecivel pra mim.",
			},
		},
	},
	{
		tema:      "O celular na escola: aliado ou distração?",
		genero:    "Artigo de opinião",
		enunciado: "A escola discute uma regra para o uso do celular em sala. Escreva um artigo de opinião defendendo o seu ponto de vista, com argumentos e exemplos.",
		turmas:    []string{"9º A"},
		prazoDias: -3, criadaHa: 16,
		plano: []string{devolvida, devolvida, devolvida, devolvida, devolvida, devolvida, parcial, nova, devolvida},
		blocos: [][]string{
			{
				"A proibição do celular nas salas de aula voltou ao debate depois da nova lei federal. Na minha opinião, o aparelho não deve ser banido, e sim usado com regras claras, porque pode ser uma ferramenta poderosa de aprendizagem.",
				"Na minha opinião o celular pode ajudar muito nas aulas, desde que exista regra. Ele é rapido para pesquisar uma palavra ou uma noticia.",
				"Na minha opinião o celular é bom. Mais tem gente que fica so nas redes sociais e não presta atenção.",
			},
			{
				"Por exemplo, no último trabalho de matemática, a turma usou um aplicativo de gráficos para analisar dados da própria escola. Além disso, é possível gravar explicações e revisar o conteúdo em casa. No entanto, sem combinados, a distração vence: notificações interrompem a atenção a todo momento.",
				"O ultimo trabalho de matematica eu fiz com um aplicativo de gráficos. Tambem dá pra gravar a explicação e estudar depois em casa, porem a escola precisa combinar regras claras com os alunos.",
				"Eu uso o celular pra tudo. Alguem sempre vai usar errado com ou sem proibição.",
			},
			{
				"Portanto, defendo que o celular fique guardado durante as aulas e seja liberado apenas nas atividades planejadas pelo professor. Assim, a tecnologia deixa de ser uma distração e passa a ser uma aliada da aprendizagem.",
				"Por isso eu defendo o uso do celular com combinados na escola. O importante é que ele seja uma ferramenta e não uma distração.",
				"Proibir tudo é mais dificil do que ensinar a usar direito. É isso.",
			},
		},
	},
	{
		tema:      "Carta ao prefeito sobre o nosso bairro",
		genero:    "Carta argumentativa",
		enunciado: "Escreva uma carta ao prefeito apresentando um problema do seu bairro e propondo uma solução. Use argumentos e seja respeitoso.",
		turmas:    []string{"9º A"},
		prazoDias: -20, encerrada: true, criadaHa: 28,
		plano: []string{devolvida, devolvida, devolvida, devolvida, devolvida, devolvida, devolvida, devolvida, devolvida, devolvida},
		blocos: [][]string{
			{
				"Senhor prefeito, escrevo em nome dos moradores do Jardim das Flores para relatar o abandono da praça central, que já foi o principal espaço de convivência do bairro.",
				"Senhor prefeito, escrevo pra falar sobre a praça do meu bairro. A praça ja foi um lugar bonito, mais tem lixo em todo canto agora.",
				"Senhor prefeito, a praça do meu bairro ta muito feia. Tem lixo pra todo lado.",
			},
			{
				"Hoje há lixo acumulado, bancos quebrados e pouca iluminação. As crianças não têm onde brincar, e as famílias evitam sair à noite por falta de segurança. Quando uma lâmpada queima, a troca demora meses.",
				"As crianças não têm onde brincar e as familias ficam em casa. Tambem falta iluminação e ninguem se sente seguro à noite.",
				"Derrepente uma lâmpada queima e demora meses pra trocar. Ninguem vai na praça.",
			},
			{
				"Pedimos que a praça seja limpa semanalmente, que as lâmpadas sejam trocadas e que se instale uma quadra. Os moradores se comprometem a cuidar do espaço em mutirões mensais. Agradeço a atenção e aguardo uma resposta.",
				"Peço que a praça seja limpa todo sabado e que coloquem mais lixeiras. Os moradores podem ajudar a cuidar, porem sem a prefeitura é muito dificil mudar.",
				"Cê pode contar com os moradores pra cuidar. Espero uma resposta rapido.",
			},
		},
	},
	{
		tema:      "A festa da minha comunidade",
		genero:    "Narrativo",
		enunciado: "Narre uma festa ou celebração da sua comunidade, com personagens, lugar e um acontecimento inesperado.",
		turmas:    []string{"9º A"},
		prazoDias: 20, criadaHa: 1,
	},
}

// Redações avulsas (sem proposta), na correção convencional.
var temaAvulsas = "Um fim de semana diferente"

var blocosAvulsas = [][]string{
	{
		"No último fim de semana, minhas primas vieram de Salvador para nos visitar, e decidimos passar o sábado no rio perto de casa.",
		"No fim de semana as minhas primas vieram de longe pra visitar a gente. Fomos ao rio e ja na chegada começou a chover forte.",
		"No fim de semana minhas primas vieram. Derrepente começou a chover.",
	},
	{
		"Logo na chegada começou a chover forte, mas ninguém desistiu: abrimos as toalhas debaixo da mangueira e comemos bolo de milho com suco de caju enquanto a chuva passava.",
		"Tambem levamos bolo de milho e suco de caju. Derrepente apareceu um barco com pescadores cantando.",
		"Cê não imagina o tanto de peixe que eles pescaram. Foi muito legal.",
	},
	{
		"Foi um dia inesquecível, e a volta, mesmo demorada, ficou cheia de histórias para contar.",
		"Foi um dia inesquecivel pra toda a familia, porem a volta de onibus foi demorada.",
		"Foi um dia inesquecivel.",
	},
}

var comentariosProfessor = []string{
	"Muito bem! Suas ideias estão claras. Revise os acentos indicados na reescrita.",
	"Bom texto, com argumentos bem escolhidos. Atenção à pontuação nas orações longas.",
	"Gostei da sua proposta de intervenção. Detalhe melhor o meio de execução na próxima.",
	"Seu texto está bem organizado. Revise as palavras marcadas e evite marcas da fala no texto formal.",
	"Ótimo repertório! Na reescrita, cuide da vírgula antes de \"mas\" e \"porém\".",
	"Você evoluiu bastante. Continue lendo e escrevendo com regularidade!",
}
