package detector

// BakeKind names the docker buildx bake convention.
const BakeKind = "bake"

// bakeNames are the files docker buildx bake reads by default.
var bakeNames = []string{"docker-bake.hcl", "docker-bake.json"}

// bakeDetector lists a docker-bake file as build and push.
type bakeDetector struct{}

func (bakeDetector) Kind() string { return BakeKind }

func (d bakeDetector) Detect(dir string) *Source {
	for _, name := range bakeNames {
		if !isFile(dir, name) {
			continue
		}
		return &Source{
			Kind:    BakeKind,
			File:    name,
			Command: []string{"docker", "buildx", "bake"},
			Targets: []*Target{
				{Name: "build", Description: "Build the images " + name + " names", Args: []string{"-f", name}},
				{Name: "push", Description: "Build and push the images " + name + " names", Args: []string{"-f", name, "--push"}},
			},
		}
	}
	return nil
}
