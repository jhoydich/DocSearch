// gen-test-docs creates a set of sample .docx files in the test_docs directory.
// Run once with: go run ./cmd/gen-test-docs
package main

import (
	"archive/zip"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	outDir := "test_docs"
	if err := os.MkdirAll(outDir, 0755); err != nil {
		log.Fatalf("failed to create output dir: %v", err)
	}

	for _, doc := range documents {
		path := filepath.Join(outDir, doc.filename)
		if err := writeDocx(path, doc.paragraphs); err != nil {
			log.Fatalf("failed to write %s: %v", doc.filename, err)
		}
		fmt.Printf("created %s\n", path)
	}
}

// ── Document content ──────────────────────────────────────────────────────────

type document struct {
	filename   string
	paragraphs []string
}

var documents = []document{
	{
		filename: "climate_change_and_renewable_energy.docx",
		paragraphs: []string{
			"Climate Change and Renewable Energy",
			"Climate change is one of the most pressing challenges facing humanity in the 21st century. Rising global temperatures, driven primarily by the accumulation of greenhouse gases such as carbon dioxide and methane, are causing widespread disruptions to ecosystems, weather patterns, and human societies around the world.",
			"The Intergovernmental Panel on Climate Change (IPCC) has consistently warned that without significant reductions in greenhouse gas emissions, global average temperatures could rise by more than 3 degrees Celsius above pre-industrial levels by 2100. Such a rise would have catastrophic consequences, including the widespread loss of biodiversity, rising sea levels threatening coastal communities, and more frequent and severe extreme weather events such as hurricanes, droughts, and wildfires.",
			"Renewable energy stands at the forefront of efforts to decarbonise the global economy. Solar photovoltaic technology has seen remarkable cost reductions over the past two decades, with the price of utility-scale solar falling by more than 90 percent since 2010. Wind energy, both onshore and offshore, has similarly become one of the cheapest sources of electricity generation in many parts of the world.",
			"Energy storage technology is a critical component of the transition to renewable energy. Lithium-ion batteries, which power everything from electric vehicles to grid-scale storage systems, have also experienced dramatic cost reductions. Advances in solid-state battery technology promise even greater energy density and safety improvements in the coming decade.",
			"Governments around the world are adopting a range of policies to accelerate the deployment of renewable energy. Carbon pricing mechanisms, renewable portfolio standards, and investment tax credits have all proven effective in driving down emissions and increasing the share of clean energy in national electricity grids. The European Union's Green Deal and the United States Inflation Reduction Act represent landmark legislative commitments to clean energy transition.",
			"The transition to renewable energy also presents significant economic opportunities. The clean energy sector is now one of the fastest-growing sources of employment globally, with millions of jobs in solar installation, wind turbine manufacturing, and energy efficiency retrofitting. Many economists argue that investing in green infrastructure can deliver strong returns while simultaneously reducing the long-term costs of climate-related damages.",
			"Challenges remain, however. Grid integration of variable renewable sources requires investments in transmission infrastructure and demand-side flexibility. Energy access in developing nations, where hundreds of millions of people still lack reliable electricity, demands tailored solutions that blend renewables with local storage and distribution systems. International cooperation, technology transfer, and climate finance will be essential to ensuring a just and equitable energy transition.",
		},
	},
	{
		filename: "artificial_intelligence_in_healthcare.docx",
		paragraphs: []string{
			"Artificial Intelligence in Healthcare",
			"Artificial intelligence is rapidly transforming the landscape of modern medicine, offering the potential to improve diagnostic accuracy, accelerate drug discovery, personalise treatment plans, and reduce healthcare costs. From medical imaging analysis to predictive analytics, AI-powered tools are increasingly being integrated into clinical workflows across hospitals and health systems worldwide.",
			"One of the most promising applications of AI in healthcare is in the field of medical imaging. Deep learning models, trained on millions of labelled scans, have demonstrated performance comparable to or exceeding that of specialist radiologists in detecting conditions such as diabetic retinopathy, skin cancer, and lung nodules. Google DeepMind's AlphaFold breakthrough, which predicted the three-dimensional structure of virtually every known protein, has opened new frontiers in drug target discovery and our understanding of biological processes.",
			"AI is also playing an increasingly important role in clinical decision support. Natural language processing models can analyse vast quantities of electronic health records to identify patients at risk of sepsis, hospital readmission, or deterioration, enabling clinicians to intervene earlier and more effectively. Predictive models are being deployed to optimise operating room scheduling, reduce medication errors, and flag abnormal laboratory results.",
			"Drug discovery and development is another domain where AI is delivering transformative value. Traditional drug discovery pipelines can take more than a decade and cost billions of dollars. AI-driven approaches, including generative molecular design and virtual screening, can dramatically compress timelines by predicting which candidate molecules are most likely to be safe and effective before expensive laboratory tests are conducted.",
			"The deployment of AI in healthcare raises important ethical and regulatory questions. Ensuring that AI systems are trained on diverse and representative datasets is critical to avoiding the perpetuation of health disparities. Algorithmic transparency and explainability are particularly important in high-stakes clinical settings, where clinicians need to understand and trust the reasoning behind AI-generated recommendations.",
			"Data privacy is a central concern, as AI models require access to large volumes of sensitive patient information. Federated learning techniques, which allow models to be trained across multiple institutions without sharing raw data, offer a promising approach to balancing the need for large datasets with privacy protection. Regulatory frameworks such as the EU AI Act and FDA guidance on software as a medical device are evolving to provide clearer standards for the development and deployment of health AI.",
			"Despite the enormous promise of AI in healthcare, widespread adoption requires careful attention to implementation and change management. Clinicians must be trained to work effectively alongside AI tools, understanding both their capabilities and limitations. Patient trust must be earned through transparency and demonstrated benefit. When these conditions are met, AI has the potential to be one of the most powerful tools ever developed for improving human health.",
		},
	},
	{
		filename: "mars_exploration_and_space_missions.docx",
		paragraphs: []string{
			"Mars Exploration and Space Missions",
			"Mars has captivated human imagination for centuries, and in the modern era it has become the primary target of robotic and, increasingly, crewed space exploration. The red planet's relative proximity to Earth, its day length similar to our own, and the tantalising evidence of ancient liquid water on its surface make it a compelling destination for both scientific inquiry and the long-term future of humanity as a multi-planetary species.",
			"NASA's Mars Exploration Program has delivered a succession of landmark achievements. The Mars rovers, from Sojourner in 1997 to Curiosity and Perseverance today, have transformed our understanding of Martian geology and climate history. Perseverance, which landed in Jezero Crater in February 2021, carries the Ingenuity helicopter, which became the first powered aircraft to fly on another planet. The rover is also collecting rock cores for a future sample return mission, which scientists hope will finally answer the question of whether Mars ever harboured microbial life.",
			"The question of Martian life is at the heart of much of the scientific interest in the planet. Geochemical analysis suggests that Mars once had a thicker atmosphere, a global magnetic field, and vast lakes and rivers of liquid water. Whether life had the opportunity to arise and, if so, whether any remnants survive today in protected subsurface environments is one of the great unanswered questions in science. The discovery of even simple fossilised microbial life on Mars would have profound implications for our understanding of life's prevalence in the universe.",
			"The prospect of human missions to Mars has moved from science fiction toward engineering reality in recent decades. NASA's Artemis program aims to return humans to the Moon as a stepping stone to Mars. SpaceX, founded by Elon Musk, has developed the Starship launch vehicle with an explicit goal of enabling large-scale human settlement of Mars. The challenges of a crewed Mars mission are formidable, including radiation exposure during the six-to-nine month transit, the physiological effects of long-duration microgravity, and the need for closed-loop life support and in-situ resource utilisation.",
			"In-situ resource utilisation, or ISRU, refers to the use of local Martian materials to produce propellant, water, oxygen, and building materials. The Mars Oxygen In-Situ Resource Utilisation Experiment, or MOXIE, aboard Perseverance has already demonstrated the ability to produce oxygen from the carbon dioxide-rich Martian atmosphere. Scaling up such technologies will be essential for sustainable human presence on Mars.",
			"International cooperation and commercial participation are shaping the future of Mars exploration. China's Tianwen-1 mission successfully delivered the Zhurong rover to the Martian surface in 2021, marking China's arrival as a major player in planetary exploration. The European Space Agency contributes to several Mars missions, including the ExoMars program. The involvement of private companies, particularly SpaceX and Blue Origin, is dramatically reducing the cost of access to space and accelerating the pace of development.",
			"The colonisation of Mars, if it proves technically feasible, raises profound questions about planetary protection, governance, and the ethics of terraforming an entire world. Scientists advocate for careful stewardship of Mars to preserve its scientific value and to prevent the contamination of any potential native life. How humanity navigates these questions will define our relationship not only with Mars but with the cosmos itself.",
		},
	},
	{
		filename: "history_of_the_internet.docx",
		paragraphs: []string{
			"The History of the Internet",
			"The internet is arguably the most transformative technological development of the 20th century, reshaping how human beings communicate, access information, conduct commerce, and organise society. Its origins lie in the cold war era research programs of the United States government, but it has since evolved into a global infrastructure connecting billions of people and devices.",
			"The precursor to the modern internet was ARPANET, the Advanced Research Projects Agency Network, funded by the US Department of Defense and first brought online in 1969. ARPANET was designed to enable communication between geographically dispersed research computers, and its packet-switching architecture represented a radical departure from the circuit-switched telephone networks of the time. On October 29, 1969, the first message was sent from UCLA to Stanford Research Institute. The system crashed after just the first two letters, but the era of networked computing had begun.",
			"Throughout the 1970s, researchers developed the foundational protocols that would underpin the modern internet. Vinton Cerf and Robert Kahn developed TCP/IP, the Transmission Control Protocol and Internet Protocol, published in 1974. This protocol suite provided a common language for diverse computer networks to communicate with one another, laying the groundwork for the eventual interconnection of thousands of independent networks into a single global internet.",
			"The Domain Name System, introduced in 1983, made the growing network far more navigable by translating human-readable domain names into numerical IP addresses. The same year, ARPANET formally adopted TCP/IP as its standard protocol, marking the true birth of the internet in its modern form. Throughout the 1980s, the internet remained primarily the domain of academic institutions, government agencies, and research laboratories.",
			"The invention that truly unleashed the internet on the world was the World Wide Web, conceived by Tim Berners-Lee at CERN in 1989 and made publicly available in 1991. The web introduced hypertext, a system of linked documents accessible through standardised URLs and rendered by web browsers, that made the internet intuitive and accessible to non-technical users. The release of the Mosaic browser in 1993 triggered an explosion of public interest, and the dot-com boom of the mid-to-late 1990s saw enormous investment in internet-based businesses.",
			"The 2000s and 2010s witnessed the rise of Web 2.0, characterised by user-generated content, social media, and the participatory web. Platforms such as Wikipedia, YouTube, Facebook, Twitter, and later Instagram fundamentally changed how people create and consume information and maintain social relationships. Mobile smartphones transformed internet access, putting connected devices into billions of pockets worldwide and enabling new models of commerce, communication, and entertainment.",
			"Today the internet faces profound challenges alongside its remarkable achievements. Disinformation, cybersecurity threats, platform monopolies, privacy erosion, and digital divides between the connected and unconnected demand thoughtful policy responses. The architecture of the early internet, designed for openness and resilience rather than security and accountability, is straining under pressures its creators could not have anticipated. How societies govern the internet in the coming decades will shape the character of global civilisation.",
		},
	},
	{
		filename: "mediterranean_cuisine_and_cooking.docx",
		paragraphs: []string{
			"Mediterranean Cuisine and Cooking",
			"Mediterranean cuisine encompasses the diverse and vibrant culinary traditions of the countries bordering the Mediterranean Sea, stretching from Spain and Morocco in the west to Greece, Turkey, and Lebanon in the east. Characterised by an emphasis on fresh vegetables, legumes, whole grains, olive oil, and seafood, Mediterranean cooking is celebrated not only for its extraordinary flavour but also for its well-documented health benefits.",
			"The Mediterranean diet, which has its origins in the traditional food practices of countries such as Greece, Italy, and Spain, has been the subject of extensive scientific research. Epidemiological studies consistently show that populations following this dietary pattern have lower rates of heart disease, type 2 diabetes, certain cancers, and neurodegenerative conditions such as Alzheimer's disease. The diet is rich in monounsaturated fats from olive oil, antioxidants from colourful vegetables and fruits, and anti-inflammatory compounds from herbs and legumes.",
			"Olive oil is the cornerstone of Mediterranean cooking. Cold-pressed extra virgin olive oil, with its fruity aroma and peppery finish, is used generously for sautéing, dressing salads, finishing soups and stews, and dipping bread. The olive groves of Crete, Tuscany, Andalusia, and the Levant have shaped the landscapes and economies of these regions for millennia. Choosing a high-quality extra virgin olive oil with a harvest date on the label is one of the most impactful steps a home cook can take to improve their cooking.",
			"Herbs and spices play a defining role in Mediterranean flavour profiles. Fresh basil, oregano, thyme, rosemary, and mint are used abundantly in Italian, Greek, and Provençal cooking. The cuisines of North Africa and the Levant incorporate warming spices such as cumin, coriander, cinnamon, and sumac, reflecting centuries of spice trade and cultural exchange. Za'atar, a blend of dried thyme, sesame seeds, and sumac, is a staple condiment across the eastern Mediterranean.",
			"Legumes are a central source of protein in Mediterranean cooking, reflecting both the agricultural traditions of the region and the practical wisdom of cuisines developed in climates where meat was historically expensive. Chickpeas form the basis of hummus and falafel, two of the most widely loved dishes of the Levantine kitchen. Lentils are simmered with cumin and lemon into warming soups, or dressed with caramelised onions in the Syrian dish mujaddara. White beans are braised with tomatoes and sage in the Tuscan style.",
			"Seafood is another pillar of Mediterranean cuisine, unsurprisingly given the proximity of so many of its culinary traditions to the sea. Grilled whole fish drizzled with lemon and olive oil, slow-braised octopus with red wine and tomatoes, and crispy fried calamari are staples of Greek and Italian coastal cooking. The Spanish tradition of paella, with its saffron-perfumed rice and combination of shellfish, chicken, and rabbit, is one of the most iconic dishes in world cooking.",
			"Sharing food with others is perhaps the most important principle underlying Mediterranean culinary culture. Meals are leisurely affairs, built around multiple small dishes, good conversation, and the pleasures of communal eating. The mezze table of the eastern Mediterranean, laden with dips, salads, olives, cheese, and flatbreads, epitomises this spirit of abundance and generosity. Learning to cook in the Mediterranean tradition is ultimately less about mastering specific recipes and more about cultivating a philosophy of cooking with the best seasonal ingredients and sharing the results with those you love.",
		},
	},
}

// ── DOCX writer ───────────────────────────────────────────────────────────────

const contentTypes = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
  <Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>
  <Default Extension="xml" ContentType="application/xml"/>
  <Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/>
</Types>`

const rootRels = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
  <Relationship Id="rId1"
    Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument"
    Target="word/document.xml"/>
</Relationships>`

const wordRels = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
</Relationships>`

func buildDocumentXML(paragraphs []string) string {
	const ns = `xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"`
	var sb strings.Builder
	sb.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`)
	sb.WriteString("\n<w:document " + ns + ">\n<w:body>\n")
	for _, p := range paragraphs {
		sb.WriteString("  <w:p>\n    <w:r>\n      <w:t xml:space=\"preserve\">")
		sb.WriteString(xmlEscape(p))
		sb.WriteString("</w:t>\n    </w:r>\n  </w:p>\n")
	}
	sb.WriteString("</w:body>\n</w:document>")
	return sb.String()
}

func xmlEscape(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	s = strings.ReplaceAll(s, "\"", "&quot;")
	return s
}

func writeDocx(path string, paragraphs []string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	w := zip.NewWriter(f)
	defer w.Close()

	files := map[string]string{
		"[Content_Types].xml":          contentTypes,
		"_rels/.rels":                  rootRels,
		"word/_rels/document.xml.rels": wordRels,
		"word/document.xml":            buildDocumentXML(paragraphs),
	}

	for name, content := range files {
		fw, err := w.Create(name)
		if err != nil {
			return fmt.Errorf("zip create %s: %w", name, err)
		}
		if _, err := fw.Write([]byte(content)); err != nil {
			return fmt.Errorf("zip write %s: %w", name, err)
		}
	}
	return nil
}
