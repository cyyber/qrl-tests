package testsuite

import (
	"github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
)

type JSONObject = map[string]any

func ExpectFields(fields JSONObject, names ...string) {
	ginkgo.GinkgoHelper()
	for _, name := range names {
		gomega.Expect(fields).To(gomega.HaveKeyWithValue(name, gomega.Not(gomega.BeNil())), "field %q", name)
	}
}

func ExpectNullFields(fields JSONObject, names ...string) {
	ginkgo.GinkgoHelper()
	for _, name := range names {
		gomega.Expect(fields).To(gomega.HaveKeyWithValue(name, gomega.BeNil()), "field %q", name)
	}
}
