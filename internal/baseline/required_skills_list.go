package baseline

// RequiredSkillsListSchema identifies the Required Skills List contract.
const RequiredSkillsListSchema = "roundfix/baseline-required-skills/v1"

// RequiredSkillsList pairs every embedded module with its own required skills.
type RequiredSkillsList struct {
	Schema  string                 `json:"schema"`
	Modules []RequiredSkillsModule `json:"modules"`
}

// RequiredSkillsModule lists one module's direct skill requirements.
type RequiredSkillsModule struct {
	Module string   `json:"module"`
	Skills []string `json:"skills"`
}

// RequiredSkillsList returns the embedded modules and their sorted direct skills.
func (c *Catalog) RequiredSkillsList() (RequiredSkillsList, error) {
	list := RequiredSkillsList{Schema: RequiredSkillsListSchema, Modules: make([]RequiredSkillsModule, 0)}
	for _, id := range c.ModuleIDs() {
		skills, err := c.RequiredSkills([]string{id})
		if err != nil {
			return RequiredSkillsList{}, err
		}
		if skills == nil {
			skills = []string{}
		}
		list.Modules = append(list.Modules, RequiredSkillsModule{Module: id, Skills: skills})
	}
	return list, nil
}
