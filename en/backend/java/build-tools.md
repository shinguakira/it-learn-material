# Java Build Tools: Maven, Gradle, and Ant

[← Back to Java](README.md)

![Maven](https://img.shields.io/badge/(Apache)_Maven-C71A36?style=for-the-badge&logo=apachemaven&logoColor=white)
![Gradle](https://img.shields.io/badge/Gradle-02303A?style=for-the-badge&logo=gradle&logoColor=white)
![Ant](https://img.shields.io/badge/(Apache)_Ant-A81C7D?style=for-the-badge&logo=apache&logoColor=white)

A **build tool** automates compiling source code, managing dependencies, running tests, and packaging the result (JAR/WAR). In the Java world, three tools dominate: **(Apache) Maven**, **Gradle**, and (rarely today) **(Apache) Ant**.

> [!TIP]
> **TL;DR** — In 2026, new projects use **Maven** or **Gradle**. Ant is essentially legacy-only.

## Quick Comparison

| Feature | 🟥 (Apache) Maven | 🟩 Gradle | 🟪 (Apache) Ant (legacy) |
|---|---|---|---|
| First released | 2004 | 2007 | 2000 |
| Config format | XML (`pom.xml`) | Groovy or Kotlin DSL (`build.gradle` / `build.gradle.kts`) | XML (`build.xml`) |
| Style | Declarative (convention over configuration) | Declarative + scriptable | Imperative (you script every step) |
| Dependency management | Built-in (Maven Central) | Built-in (Maven Central + others) | Manual (or via Ivy add-on) |
| Build speed | Medium | Fast (incremental + build cache + daemon) | Fast, simple |
| Real-world usage today | ✅ Very common | ✅ Very common | ⚠️ Rare (maintenance only) |

---

## 🟥 (Apache) Maven

![Maven](https://img.shields.io/badge/Build_Tool-Maven-C71A36?style=flat-square&logo=apachemaven&logoColor=white)
![Since](https://img.shields.io/badge/Since-2004-blue?style=flat-square)
![Config](https://img.shields.io/badge/Config-XML-orange?style=flat-square)

Maven introduced **convention over configuration**: a standard project layout (`src/main/java`, `src/test/java`), a standard lifecycle (`compile` → `test` → `package` → `install` → `deploy`), and a central dependency repository (**Maven Central**).

### Example `pom.xml`

```xml
<project>
  <modelVersion>4.0.0</modelVersion>
  <groupId>com.example</groupId>
  <artifactId>myapp</artifactId>
  <version>1.0.0</version>

  <dependencies>
    <dependency>
      <groupId>org.springframework.boot</groupId>
      <artifactId>spring-boot-starter-web</artifactId>
      <version>3.2.0</version>
    </dependency>
  </dependencies>
</project>
```

Run `mvn package` and it compiles, tests, and produces a JAR — no scripting needed.

### ✅ Strengths
- Standardized project structure: any Maven dev can drop into any Maven project.
- Excellent dependency management with transitive resolution.
- IDE support is rock solid (IntelliJ, Eclipse, VS Code).

### ❌ Weaknesses
- XML is verbose for custom logic.
- Hard to express "non-standard" builds — fighting Maven is painful.
- Slower than Gradle on large multi-module projects.

### 🏢 Who uses it
- **Enterprise Java shops**: banks, fintech, insurance, telcos.
- **Spring Boot projects** — Maven is the default in [start.spring.io](https://start.spring.io).
- Companies like **Goldman Sachs, JPMorgan, Capital One, IBM, Oracle, Red Hat**.
- Apache Software Foundation projects (Kafka, Tomcat, etc., often dual-supported).

### 🧰 Typical tech stack
> Java/Kotlin + Spring Boot + **Maven** + JUnit + Jenkins/GitHub Actions + Docker.

---

## 🟩 Gradle

![Gradle](https://img.shields.io/badge/Build_Tool-Gradle-02303A?style=flat-square&logo=gradle&logoColor=white)
![Since](https://img.shields.io/badge/Since-2007-blue?style=flat-square)
![Config](https://img.shields.io/badge/Config-Groovy_%2F_Kotlin_DSL-7F52FF?style=flat-square)

Gradle combines Maven's conventions with a real programming language (Groovy or Kotlin) for the build script. It is fast thanks to **incremental builds**, a **build cache**, and a **long-lived daemon**.

### Example `build.gradle.kts` (Kotlin DSL)

```kotlin
plugins {
    java
    id("org.springframework.boot") version "3.2.0"
}

repositories { mavenCentral() }

dependencies {
    implementation("org.springframework.boot:spring-boot-starter-web")
    testImplementation("org.springframework.boot:spring-boot-starter-test")
}
```

### ✅ Strengths
- Concise, readable scripts; easy to add custom logic.
- Fast: incremental compilation, parallel execution, daemon, remote cache.
- First-class support for **multi-module / monorepo** builds.
- **The official Android build tool** — every Android Studio project uses Gradle.

### ❌ Weaknesses
- Two DSL flavors (Groovy and Kotlin) can confuse newcomers.
- More magic than Maven; debugging build issues can be harder.
- Plugin API has changed across versions, occasionally breaking upgrades.

### 🏢 Who uses it
- **Android development** — mandatory (Google).
- **Modern startups and product companies**: Netflix, LinkedIn, Airbnb, Square, Stripe (JVM services), Spotify.
- **Large-scale monorepos** where build speed matters.
- Kotlin-heavy backends (JetBrains itself uses Gradle).

### 🧰 Typical tech stack
> **Backend**: Kotlin/Java + Spring Boot or Micronaut/Quarkus + **Gradle** + JUnit5 + GitHub Actions.
> **Android**: Kotlin + Android SDK + **Gradle** + Jetpack Compose.

---

## 🟪 (Apache) Ant *(legacy — least used)*

![Ant](https://img.shields.io/badge/Build_Tool-Ant-A81C7D?style=flat-square&logo=apache&logoColor=white)
![Since](https://img.shields.io/badge/Since-2000-blue?style=flat-square)
![Status](https://img.shields.io/badge/Status-Legacy-lightgrey?style=flat-square)

> [!WARNING]
> Mostly found in legacy enterprise/government systems built in the early 2000s — **recognize it, don't adopt it.**

Ant is the oldest of the three. Build steps are **targets** in an XML file (`build.xml`), like a Java-flavored Makefile.

```xml
<project name="MyApp" default="jar">
  <target name="compile">
    <javac srcdir="src" destdir="build/classes"/>
  </target>
  <target name="jar" depends="compile">
    <jar destfile="build/myapp.jar" basedir="build/classes"/>
  </target>
</project>
```

---

## 🎯 How to Choose

> [!NOTE]
> - **New backend project** → 🟩 **Gradle** for speed/Kotlin, 🟥 **Maven** for stability and the biggest community.
> - **Android project** → 🟩 **Gradle** (no real choice).
> - **Existing project** → use whatever it already uses; migration is rarely worth it.
> - **Ant** → only if you're stuck maintaining a legacy system.

## 📚 Further Reading

- [Maven — Getting Started](https://maven.apache.org/guides/getting-started/)
- [Gradle — User Manual](https://docs.gradle.org/current/userguide/userguide.html)
- [Apache Ant Manual](https://ant.apache.org/manual/) *(legacy reference)*
