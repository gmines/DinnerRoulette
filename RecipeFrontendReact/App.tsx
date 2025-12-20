/**
 * Sample React Native App
 * https://github.com/facebook/react-native
 *
 * @format
 */

import React, {useEffect, useState} from 'react';
import type {PropsWithChildren} from 'react';
import {
  Button,
  ScrollView,
  StatusBar,
  StyleSheet,
  Text,
  useColorScheme,
  View,
} from 'react-native';

import {
  Colors,
  DebugInstructions,
  Header,
  LearnMoreLinks,
  ReloadInstructions,
} from 'react-native/Libraries/NewAppScreen';
import {
  addIngredient,
  fetchIngredients,
  fetchWeeklyMenus,
  searchRecipes,
} from './src/api';

type SectionProps = PropsWithChildren<{
  title: string;
}>;

function Section({children, title}: SectionProps): React.JSX.Element {
  const isDarkMode = useColorScheme() === 'dark';
  return (
    <View style={styles.sectionContainer}>
      <Text
        style={[
          styles.sectionTitle,
          {
            color: isDarkMode ? Colors.white : Colors.black,
          },
        ]}>
        {title}
      </Text>
      <Text
        style={[
          styles.sectionDescription,
          {
            color: isDarkMode ? Colors.light : Colors.dark,
          },
        ]}>
        {children}
      </Text>
    </View>
  );
}

function App(): React.JSX.Element {
  const isDarkMode = useColorScheme() === 'dark';
  const [ingredients, setIngredients] = useState([]);
  const [weeklyMenus, setWeeklyMenus] = useState([]);
  const [recipes, setRecipes] = useState([]);

  const backgroundStyle = {
    backgroundColor: isDarkMode ? Colors.darker : Colors.lighter,
  };

  /*
   * To keep the template simple and small we're adding padding to prevent view
   * from rendering under the System UI.
   * For bigger apps the recommendation is to use `react-native-safe-area-context`:
   * https://github.com/AppAndFlow/react-native-safe-area-context
   *
   * You can read more about it here:
   * https://github.com/react-native-community/discussions-and-proposals/discussions/827
   */
  const safePadding = '5%';

  useEffect(() => {
    // Fetch initial data
    fetchIngredients()
      .then(data => setIngredients(data))
      .catch(err => console.error(err));

    fetchWeeklyMenus()
      .then(data => setWeeklyMenus(data))
      .catch(err => console.error(err));
  }, []);

  const handleSearchRecipes = () => {
    searchRecipes()
      .then(data => setRecipes(data))
      .catch(err => console.error(err));
  };

  return (
    <View style={backgroundStyle}>
      <StatusBar
        barStyle={isDarkMode ? 'light-content' : 'dark-content'}
        backgroundColor={backgroundStyle.backgroundColor}
      />
      <ScrollView
        style={backgroundStyle}>
        <View style={{paddingRight: safePadding}}>
          <Header/>
        </View>
        <View
          style={{
            backgroundColor: isDarkMode ? Colors.black : Colors.white,
            paddingHorizontal: safePadding,
            paddingBottom: safePadding,
          }}>
          <Section title="Step One">
            Edit <Text style={styles.highlight}>App.tsx</Text> to change this
            screen and then come back to see your edits.
          </Section>
          <Section title="See Your Changes">
            <ReloadInstructions />
          </Section>
          <Section title="Debug">
            <DebugInstructions />
          </Section>
          <Section title="Learn More">
            Read the docs to discover what to do next:
          </Section>
          <LearnMoreLinks />
        </View>
        <View style={styles.container}>
          <Text style={styles.title}>Ingredients</Text>
          {ingredients.map((ingredient, index) => (
            <Text key={index}>{ingredient.name}</Text>
          ))}

          <Text style={styles.title}>Weekly Menus</Text>
          {weeklyMenus.map((menu, index) => (
            <Text key={index}>{menu.weekDate}</Text>
          ))}

          <Button title="Search Recipes" onPress={handleSearchRecipes} />

          <Text style={styles.title}>Recipes</Text>
          {recipes.map((recipe, index) => (
            <Text key={index}>{recipe.title}</Text>
          ))}
        </View>
      </ScrollView>
    </View>
  );
}

// Update the backend server URL to point to the backend service
const BACKEND_SERVER_URL = "http://localhost:8080"; // Assuming the backend runs on port 8080

export default BACKEND_SERVER_URL;

const styles = StyleSheet.create({
  sectionContainer: {
    marginTop: 32,
    paddingHorizontal: 24,
  },
  sectionTitle: {
    fontSize: 24,
    fontWeight: '600',
  },
  sectionDescription: {
    marginTop: 8,
    fontSize: 18,
    fontWeight: '400',
  },
  highlight: {
    fontWeight: '700',
  },
  container: {
    flex: 1,
    padding: 16,
    backgroundColor: '#fff',
  },
  title: {
    fontSize: 20,
    fontWeight: 'bold',
    marginVertical: 10,
  },
});

export default App;
